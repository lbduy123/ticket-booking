package service

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"ticket-booking/internal/models"
	"ticket-booking/internal/repository"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *gorm.DB {
	// Use environment variables or default test database
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=ticket_booking_test sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		// Check if we should fail instead of skip (useful for CI/CD)
		strictMode := os.Getenv("TEST_STRICT_MODE") == "true"

		// Make it very clear that tests are skipped/failed and why
		t.Log("⚠️  TEST DATABASE NOT AVAILABLE ⚠️")
		t.Log("Tests are being skipped because the test database is not set up.")
		t.Log("")
		t.Log("EASIEST FIX - Use docker-compose (creates test DB automatically):")
		t.Log("  docker-compose up -d postgres")
		t.Log("")
		t.Log("Or for local PostgreSQL:")
		t.Log("  make test-db-setup")
		t.Log("")
		t.Logf("Connection error: %v", err)
		t.Log("")

		if strictMode {
			t.Log("TEST_STRICT_MODE=true: Failing test instead of skipping")
			t.Fatalf("Test database connection failed: %v", err)
		} else {
			t.Log("Tip: Set TEST_STRICT_MODE=true to fail tests instead of skipping")
			t.Skip("Skipping test: test database not available")
		}
		return nil
	}

	// Run migrations
	err = db.AutoMigrate(&models.User{}, &models.Event{}, &models.Booking{})
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return db
}

// cleanupTestDB cleans up test data
func cleanupTestDB(db *gorm.DB) {
	db.Exec("DELETE FROM bookings")
	db.Exec("DELETE FROM events")
	db.Exec("DELETE FROM users")
}

// createTestUser creates a test user
func createTestUser(db *gorm.DB, email string) *models.User {
	user := &models.User{
		Name:  "Test User",
		Email: email,
	}
	db.Create(user)
	return user
}

// createTestEvent creates a test event
func createTestEvent(db *gorm.DB, totalTickets int, price float64) *models.Event {
	event := &models.Event{
		Name:         "Test Event",
		Description:  "Test Description",
		DateTime:     time.Now().Add(24 * time.Hour),
		TotalTickets: totalTickets,
		TicketPrice:  price,
	}
	db.Create(event)
	return event
}

// mockQueueService is a mock implementation of QueueService for testing
type mockQueueService struct{}

func (m *mockQueueService) SendPaymentRequest(bookingID uint) error {
	return nil
}

func (m *mockQueueService) ScheduleBookingExpirationWithRetry(bookingID uint, ttlMinutes int, maxRetries int) error {
	return nil
}

// TestBookingService_CreateBooking_Success tests successful booking creation
func TestBookingService_CreateBooking_Success(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(db)

	// Setup
	user := createTestUser(db, "test1@example.com")
	event := createTestEvent(db, 100, 50.0)

	// Initialize repositories and services
	bookingRepo := repository.NewBookingRepository(db)
	eventRepo := repository.NewEventRepository(db)
	userRepo := repository.NewUserRepository(db)
	queueSvc := &mockQueueService{}

	bookingService := NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueSvc,
		15*time.Minute,
	)

	// Test
	ctx := context.Background()
	req := &CreateBookingRequest{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: 5,
	}

	booking, err := bookingService.CreateBooking(ctx, req)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if booking.Status != models.BookingStatusPending {
		t.Errorf("Expected booking status PENDING, got: %s", booking.Status)
	}

	if booking.TicketQuantity != 5 {
		t.Errorf("Expected ticket quantity 5, got: %d", booking.TicketQuantity)
	}

	expectedPrice := 5 * 50.0
	if booking.TotalPrice != expectedPrice {
		t.Errorf("Expected total price %.2f, got: %.2f", expectedPrice, booking.TotalPrice)
	}

	if booking.ExpiresAt == nil {
		t.Error("Expected ExpiresAt to be set")
	}
}

// TestBookingService_CreateBooking_NotEnoughTickets tests booking when not enough tickets available
func TestBookingService_CreateBooking_NotEnoughTickets(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(db)

	// Setup
	user := createTestUser(db, "test2@example.com")
	event := createTestEvent(db, 10, 50.0)

	// Initialize repositories and services
	bookingRepo := repository.NewBookingRepository(db)
	eventRepo := repository.NewEventRepository(db)
	userRepo := repository.NewUserRepository(db)
	queueSvc := &mockQueueService{}

	bookingService := NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueSvc,
		15*time.Minute,
	)

	// Test - try to book more tickets than available
	ctx := context.Background()
	req := &CreateBookingRequest{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: 15, // More than the 10 available
	}

	_, err := bookingService.CreateBooking(ctx, req)

	// Assert
	if err == nil {
		t.Fatal("Expected error for insufficient tickets, got nil")
	}

	expectedError := "not enough tickets available"
	if err.Error()[:len(expectedError)] != expectedError {
		t.Errorf("Expected error message to contain '%s', got: %v", expectedError, err)
	}
}

// TestBookingService_ConcurrentBookings tests concurrent booking scenarios
// This is the critical test for race condition handling
func TestBookingService_ConcurrentBookings(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(db)

	// Setup - create event with only 10 tickets
	event := createTestEvent(db, 10, 50.0)

	// Create 20 users who will try to book simultaneously
	users := make([]*models.User, 20)
	for i := 0; i < 20; i++ {
		users[i] = createTestUser(db, fmt.Sprintf("user%d@example.com", i))
	}

	// Initialize repositories and services
	bookingRepo := repository.NewBookingRepository(db)
	eventRepo := repository.NewEventRepository(db)
	userRepo := repository.NewUserRepository(db)
	queueSvc := &mockQueueService{}

	bookingService := NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueSvc,
		15*time.Minute,
	)

	// Test - simulate 20 concurrent booking attempts
	// Each user tries to book 1 ticket, but only 10 should succeed
	var wg sync.WaitGroup
	results := make(chan error, 20)

	ctx := context.Background()

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(userIndex int) {
			defer wg.Done()

			req := &CreateBookingRequest{
				UserID:         users[userIndex].ID,
				EventID:        event.ID,
				TicketQuantity: 1,
			}

			_, err := bookingService.CreateBooking(ctx, req)
			results <- err
		}(i)
	}

	wg.Wait()
	close(results)

	// Count successes and failures
	successCount := 0
	failureCount := 0

	for err := range results {
		if err == nil {
			successCount++
		} else {
			failureCount++
		}
	}

	// Assert - exactly 10 bookings should succeed (matching available tickets)
	if successCount != 10 {
		t.Errorf("Expected 10 successful bookings, got: %d", successCount)
	}

	if failureCount != 10 {
		t.Errorf("Expected 10 failed bookings, got: %d", failureCount)
	}

	// Verify total booked tickets in database
	totalBooked, err := bookingRepo.CountPendingAndConfirmedTicketsByEventID(ctx, db, event.ID)
	if err != nil {
		t.Fatalf("Failed to count booked tickets: %v", err)
	}

	if totalBooked != 10 {
		t.Errorf("Expected 10 total booked tickets, got: %d", totalBooked)
	}

	t.Logf("✓ Concurrency test passed: %d succeeded, %d failed out of 20 concurrent attempts", successCount, failureCount)
}

// TestBookingService_ConfirmBooking tests booking confirmation
func TestBookingService_ConfirmBooking(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(db)

	// Setup
	user := createTestUser(db, "test3@example.com")
	event := createTestEvent(db, 100, 50.0)

	bookingRepo := repository.NewBookingRepository(db)
	eventRepo := repository.NewEventRepository(db)
	userRepo := repository.NewUserRepository(db)
	queueSvc := &mockQueueService{}

	bookingService := NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueSvc,
		15*time.Minute,
	)

	// Create a booking
	ctx := context.Background()
	req := &CreateBookingRequest{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: 2,
	}

	booking, err := bookingService.CreateBooking(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create booking: %v", err)
	}

	// Test - confirm the booking
	err = bookingService.ConfirmBooking(ctx, booking.ID)
	if err != nil {
		t.Fatalf("Expected no error confirming booking, got: %v", err)
	}

	// Verify booking status changed
	updatedBooking, err := bookingRepo.GetByID(ctx, booking.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve updated booking: %v", err)
	}

	if updatedBooking.Status != models.BookingStatusConfirmed {
		t.Errorf("Expected booking status CONFIRMED, got: %s", updatedBooking.Status)
	}

	if updatedBooking.ConfirmedAt == nil {
		t.Error("Expected ConfirmedAt to be set")
	}
}

// TestBookingService_CancelBooking tests booking cancellation
func TestBookingService_CancelBooking(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(db)

	// Setup
	user := createTestUser(db, "test4@example.com")
	event := createTestEvent(db, 100, 50.0)

	bookingRepo := repository.NewBookingRepository(db)
	eventRepo := repository.NewEventRepository(db)
	userRepo := repository.NewUserRepository(db)
	queueSvc := &mockQueueService{}

	bookingService := NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueSvc,
		15*time.Minute,
	)

	// Create a booking
	ctx := context.Background()
	req := &CreateBookingRequest{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: 3,
	}

	booking, err := bookingService.CreateBooking(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create booking: %v", err)
	}

	// Test - cancel the booking
	err = bookingService.CancelBooking(ctx, booking.ID)
	if err != nil {
		t.Fatalf("Expected no error cancelling booking, got: %v", err)
	}

	// Verify booking status changed
	updatedBooking, err := bookingRepo.GetByID(ctx, booking.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve updated booking: %v", err)
	}

	if updatedBooking.Status != models.BookingStatusCancelled {
		t.Errorf("Expected booking status CANCELLED, got: %s", updatedBooking.Status)
	}

	if updatedBooking.CancelledAt == nil {
		t.Error("Expected CancelledAt to be set")
	}

	// Verify tickets are released (can book again)
	newBooking, err := bookingService.CreateBooking(ctx, &CreateBookingRequest{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: 3,
	})

	if err != nil {
		t.Fatalf("Expected to be able to rebook released tickets, got error: %v", err)
	}

	if newBooking == nil {
		t.Error("Expected new booking to be created")
	}
}

// TestBookingService_OverbookingPrevention tests that overbooking is prevented
func TestBookingService_OverbookingPrevention(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(db)

	// Setup - event with exactly 5 tickets
	event := createTestEvent(db, 5, 50.0)
	user1 := createTestUser(db, "user1@test.com")
	user2 := createTestUser(db, "user2@test.com")

	bookingRepo := repository.NewBookingRepository(db)
	eventRepo := repository.NewEventRepository(db)
	userRepo := repository.NewUserRepository(db)
	queueSvc := &mockQueueService{}

	bookingService := NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueSvc,
		15*time.Minute,
	)

	ctx := context.Background()

	// First booking - 3 tickets
	_, err := bookingService.CreateBooking(ctx, &CreateBookingRequest{
		UserID:         user1.ID,
		EventID:        event.ID,
		TicketQuantity: 3,
	})
	if err != nil {
		t.Fatalf("First booking failed: %v", err)
	}

	// Second booking - 2 tickets (should succeed, using all remaining tickets)
	_, err = bookingService.CreateBooking(ctx, &CreateBookingRequest{
		UserID:         user2.ID,
		EventID:        event.ID,
		TicketQuantity: 2,
	})
	if err != nil {
		t.Fatalf("Second booking failed: %v", err)
	}

	// Third booking - 1 ticket (should fail, no tickets left)
	_, err = bookingService.CreateBooking(ctx, &CreateBookingRequest{
		UserID:         user1.ID,
		EventID:        event.ID,
		TicketQuantity: 1,
	})
	if err == nil {
		t.Fatal("Expected third booking to fail, but it succeeded")
	}

	// Verify total bookings
	totalBooked, err := bookingRepo.CountPendingAndConfirmedTicketsByEventID(ctx, db, event.ID)
	if err != nil {
		t.Fatalf("Failed to count booked tickets: %v", err)
	}

	if totalBooked != 5 {
		t.Errorf("Expected exactly 5 booked tickets, got: %d", totalBooked)
	}

	t.Log("✓ Overbooking prevention test passed")
}

// TestBookingService_ExcludesExpiredPendingFromCount tests that expired PENDING bookings don't reduce availability
func TestBookingService_ExcludesExpiredPendingFromCount(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(db)

	// Setup - event with 10 tickets
	event := createTestEvent(db, 10, 50.0)
	user := createTestUser(db, "user1@test.com")

	bookingRepo := repository.NewBookingRepository(db)
	eventRepo := repository.NewEventRepository(db)
	userRepo := repository.NewUserRepository(db)
	queueSvc := &mockQueueService{}

	bookingService := NewBookingService(
		bookingRepo,
		eventRepo,
		userRepo,
		queueSvc,
		15*time.Minute,
	)

	ctx := context.Background()

	// Create an expired PENDING booking (should not count towards availability)
	expiredTime := time.Now().Add(-10 * time.Minute) // Expired 10 minutes ago
	expiredBooking := &models.Booking{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: 3,
		TotalPrice:     150.0,
		Status:         models.BookingStatusPending,
		ExpiresAt:      &expiredTime,
	}
	db.Create(expiredBooking)

	// Try to book 9 tickets - should succeed even though expired booking holds 3
	// Available = 10 total - 0 (expired not counted) = 10 available
	req := &CreateBookingRequest{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: 9,
	}

	booking, err := bookingService.CreateBooking(ctx, req)
	if err != nil {
		t.Fatalf("Expected booking to succeed, got error: %v", err)
	}

	if booking == nil {
		t.Fatal("Expected booking to be created")
	}

	// Verify: Total should be 9 (expired booking not counted)
	tx := db.Begin()
	totalBooked, err := bookingRepo.CountPendingAndConfirmedTicketsByEventID(ctx, tx, event.ID)
	tx.Rollback()

	if err != nil {
		t.Fatalf("Failed to count bookings: %v", err)
	}

	if totalBooked != 9 {
		t.Errorf("Expected 9 booked tickets (excluding expired), got: %d", totalBooked)
	}

	t.Log("✓ Expired PENDING bookings correctly excluded from count")
}
