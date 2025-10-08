package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"ticket-booking/internal/config"
	"ticket-booking/internal/handler"
	"ticket-booking/internal/middleware"
	"ticket-booking/internal/queue"
	"ticket-booking/internal/repository"
	"ticket-booking/internal/service"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := config.InitDatabase(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize RabbitMQ
	rabbitmq, err := queue.NewRabbitMQ(cfg.RabbitMQ.URL)
	if err != nil {
		log.Fatalf("Failed to initialize RabbitMQ: %v", err)
	}
	defer rabbitmq.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	eventRepo := repository.NewEventRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

	// Initialize services
	queueService := service.NewQueueService(rabbitmq)
	userService := service.NewUserService(userRepo)
	eventService := service.NewEventService(eventRepo, bookingRepo)
	bookingService := service.NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueService,
		cfg.Payment.GetPaymentTimeout(),
	)

	// Initialize handlers
	healthHandler := handler.NewHealthHandler()
	userHandler := handler.NewUserHandler(userService)
	eventHandler := handler.NewEventHandler(eventService)
	bookingHandler := handler.NewBookingHandler(bookingService)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start payment processor
	if err := queueService.StartPaymentProcessor(ctx, bookingService); err != nil {
		log.Fatalf("Failed to start payment processor: %v", err)
	}

	// Start expiration processor (event-driven with RabbitMQ DLX, not polling!)
	expirationService := service.NewExpirationService(rabbitmq, bookingService)
	if err := expirationService.StartExpirationProcessor(ctx); err != nil {
		log.Fatalf("Failed to start expiration processor: %v", err)
	}

	// Start fallback expiration checker as a safety net (runs every 5 minutes)
	// This is NOT the primary mechanism - it's a backup for rare RabbitMQ failures
	// In normal operation, this should rarely find anything to do
	fallbackService := service.NewFallbackExpirationService(bookingService)
	fallbackService.StartFallbackChecker(ctx, 5*time.Minute)

	// Setup Gin router
	router := setupRouter(healthHandler, userHandler, eventHandler, bookingHandler)

	// Start server in a goroutine
	serverAddr := ":" + cfg.Server.Port
	go func() {
		log.Printf("Server starting on %s", serverAddr)
		if err := router.Run(serverAddr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	cancel() // Cancel context to stop background workers

	log.Println("Server stopped")
}

// setupRouter configures and returns the Gin router
func setupRouter(
	healthHandler *handler.HealthHandler,
	userHandler *handler.UserHandler,
	eventHandler *handler.EventHandler,
	bookingHandler *handler.BookingHandler,
) *gin.Engine {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// Apply middleware
	router.Use(middleware.CORS())
	router.Use(middleware.ErrorHandler())

	// Health check endpoint
	router.GET("/health", healthHandler.HealthCheck)

	// API v1 routes
	api := router.Group("/api")
	{
		// User routes
		users := api.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.GetAllUsers)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}

		// Event routes
		events := api.Group("/events")
		{
			events.POST("", eventHandler.CreateEvent)
			events.GET("", eventHandler.GetAllEvents)
			events.GET("/:id", eventHandler.GetEvent)
			events.PUT("/:id", eventHandler.UpdateEvent)
			events.DELETE("/:id", eventHandler.DeleteEvent)
			events.GET("/:id/statistics", eventHandler.GetEventStatistics)
		}

		// Booking routes
		bookings := api.Group("/bookings")
		{
			bookings.POST("", bookingHandler.CreateBooking)
			bookings.GET("", bookingHandler.GetUserBookings)
			bookings.GET("/event", bookingHandler.GetEventBookings)
			bookings.GET("/:id", bookingHandler.GetBooking)
			bookings.POST("/:id/cancel", bookingHandler.CancelBooking)
			bookings.POST("/:id/confirm", bookingHandler.ConfirmBooking)
		}
	}

	return router
}
