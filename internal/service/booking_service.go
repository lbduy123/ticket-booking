package service

import (
	"context"
	"errors"
	"fmt"
	"ticket-booking/internal/models"
	"ticket-booking/internal/repository"
	"time"

	"gorm.io/gorm"
)

// QueueServiceInterface defines the interface for queue operations
type QueueServiceInterface interface {
	SendPaymentRequest(bookingID uint) error
	ScheduleBookingExpirationWithRetry(bookingID uint, ttlMinutes int, maxRetries int) error
}

// BookingService handles business logic for bookings
type BookingService struct {
	bookingRepo    *repository.BookingRepository
	eventRepo      *repository.EventRepository
	userRepo       *repository.UserRepository
	queueSvc       QueueServiceInterface
	paymentTimeout time.Duration
}

// NewBookingService creates a new booking service
func NewBookingService(
	bookingRepo *repository.BookingRepository,
	eventRepo *repository.EventRepository,
	userRepo *repository.UserRepository,
	queueSvc QueueServiceInterface,
	paymentTimeout time.Duration,
) *BookingService {
	return &BookingService{
		bookingRepo:    bookingRepo,
		eventRepo:      eventRepo,
		userRepo:       userRepo,
		queueSvc:       queueSvc,
		paymentTimeout: paymentTimeout,
	}
}

// CreateBookingRequest represents a booking request
type CreateBookingRequest struct {
	UserID         uint `json:"user_id" binding:"required"`
	EventID        uint `json:"event_id" binding:"required"`
	TicketQuantity int  `json:"ticket_quantity" binding:"required,min=1"`
}

// CreateBooking creates a new booking with concurrency control
// Uses pessimistic locking (SELECT FOR UPDATE) to prevent race conditions
func (s *BookingService) CreateBooking(ctx context.Context, req *CreateBookingRequest) (*models.Booking, error) {
	// Validate user exists
	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Start a transaction - this ensures atomicity
	tx := s.bookingRepo.BeginTx(ctx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Lock the event row using SELECT FOR UPDATE
	// This prevents other transactions from modifying the same event simultaneously
	// ensuring no race conditions when checking available tickets
	event, err := s.eventRepo.GetByIDForUpdate(ctx, tx, req.EventID)
	if err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	// Count total booked tickets (pending + confirmed) within the same transaction
	// This ensures we see the most up-to-date count
	bookedTickets, err := s.bookingRepo.CountPendingAndConfirmedTicketsByEventID(ctx, tx, req.EventID)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to count booked tickets: %w", err)
	}

	// Calculate available tickets
	availableTickets := event.TotalTickets - bookedTickets

	// Check if enough tickets are available
	if availableTickets < req.TicketQuantity {
		tx.Rollback()
		return nil, fmt.Errorf("not enough tickets available: requested %d, available %d", req.TicketQuantity, availableTickets)
	}

	// Calculate total price
	totalPrice := float64(req.TicketQuantity) * event.TicketPrice

	// Set expiration time for payment
	expiresAt := time.Now().Add(s.paymentTimeout)

	// Create booking with PENDING status
	booking := &models.Booking{
		UserID:         user.ID,
		EventID:        event.ID,
		TicketQuantity: req.TicketQuantity,
		TotalPrice:     totalPrice,
		Status:         models.BookingStatusPending,
		ExpiresAt:      &expiresAt,
	}

	if err := s.bookingRepo.Create(ctx, tx, booking); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Send payment request to queue asynchronously
	if err := s.queueSvc.SendPaymentRequest(booking.ID); err != nil {
		// Log error but don't fail the booking - payment can be retried
		fmt.Printf("Warning: failed to send payment request to queue: %v\n", err)
	}

	// Schedule automatic expiration using RabbitMQ DLX (event-driven, not polling!)
	// This is CRITICAL - if this fails, we risk zombie bookings
	ttlMinutes := int(s.paymentTimeout.Minutes())
	if err := s.queueSvc.ScheduleBookingExpirationWithRetry(booking.ID, ttlMinutes, 3); err != nil {
		// CRITICAL ERROR: Expiration scheduling failed after retries
		// Log as ERROR (not just warning) and mark booking for fallback handling
		fmt.Printf("ERROR: Failed to schedule expiration for booking %d after retries: %v\n", booking.ID, err)
		fmt.Printf("INFO: Booking %d will be handled by fallback expiration checker\n", booking.ID)
		// Note: We don't revert the booking because:
		// 1. User already sees confirmation
		// 2. Payment processor will handle it
		// 3. Fallback checker will catch it
		// But we could add a flag to the booking to mark it for special handling
	}

	// Reload booking with relations
	booking, err = s.bookingRepo.GetByID(ctx, booking.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload booking: %w", err)
	}

	return booking, nil
}

// ConfirmBooking confirms a pending booking after successful payment
func (s *BookingService) ConfirmBooking(ctx context.Context, bookingID uint) error {
	tx := s.bookingRepo.BeginTx(ctx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	booking, err := s.bookingRepo.GetByIDForUpdate(ctx, tx, bookingID)
	if err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("booking not found")
		}
		return fmt.Errorf("failed to get booking: %w", err)
	}

	if booking.Status != models.BookingStatusPending {
		tx.Rollback()
		return fmt.Errorf("booking is not in pending status")
	}

	if booking.IsExpired() {
		tx.Rollback()
		return fmt.Errorf("booking has expired")
	}

	if err := s.bookingRepo.UpdateStatus(ctx, tx, bookingID, models.BookingStatusConfirmed); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to confirm booking: %w", err)
	}

	return tx.Commit().Error
}

// CancelBooking cancels a booking and releases tickets
func (s *BookingService) CancelBooking(ctx context.Context, bookingID uint) error {
	tx := s.bookingRepo.BeginTx(ctx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	booking, err := s.bookingRepo.GetByIDForUpdate(ctx, tx, bookingID)
	if err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("booking not found")
		}
		return fmt.Errorf("failed to get booking: %w", err)
	}

	if booking.Status == models.BookingStatusCancelled {
		tx.Rollback()
		return fmt.Errorf("booking is already cancelled")
	}

	if booking.Status == models.BookingStatusConfirmed {
		tx.Rollback()
		return fmt.Errorf("cannot cancel confirmed booking")
	}

	if err := s.bookingRepo.UpdateStatus(ctx, tx, bookingID, models.BookingStatusCancelled); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to cancel booking: %w", err)
	}

	return tx.Commit().Error
}

// GetBookingByID retrieves a booking by ID
func (s *BookingService) GetBookingByID(ctx context.Context, id uint) (*models.Booking, error) {
	return s.bookingRepo.GetByID(ctx, id)
}

// GetBookingsByUserID retrieves all bookings for a user
func (s *BookingService) GetBookingsByUserID(ctx context.Context, userID uint) ([]models.Booking, error) {
	return s.bookingRepo.GetByUserID(ctx, userID)
}

// GetBookingsByEventID retrieves all bookings for an event
func (s *BookingService) GetBookingsByEventID(ctx context.Context, eventID uint) ([]models.Booking, error) {
	return s.bookingRepo.GetByEventID(ctx, eventID)
}
