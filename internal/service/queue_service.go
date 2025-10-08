package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"ticket-booking/internal/queue"
	"time"
)

// QueueService handles queue operations for payment processing and expiration
type QueueService struct {
	rabbitmq *queue.RabbitMQ
}

// NewQueueService creates a new queue service
func NewQueueService(rabbitmq *queue.RabbitMQ) *QueueService {
	return &QueueService{
		rabbitmq: rabbitmq,
	}
}

// PaymentRequest represents a payment request message
type PaymentRequest struct {
	BookingID uint      `json:"booking_id"`
	Timestamp time.Time `json:"timestamp"`
}

// SendPaymentRequest sends a payment request to the queue
func (s *QueueService) SendPaymentRequest(bookingID uint) error {
	request := PaymentRequest{
		BookingID: bookingID,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal payment request: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.rabbitmq.PublishMessage(ctx, data); err != nil {
		return fmt.Errorf("failed to publish payment request: %w", err)
	}

	log.Printf("Payment request sent for booking ID: %d", bookingID)
	return nil
}

// ScheduleBookingExpiration schedules a booking to be cancelled after TTL expires
// Uses RabbitMQ Dead Letter Exchange (DLX) for event-driven expiration
func (s *QueueService) ScheduleBookingExpiration(bookingID uint, ttlMinutes int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.rabbitmq.PublishBookingExpiration(ctx, bookingID, ttlMinutes)
}

// ScheduleBookingExpirationWithRetry schedules expiration with retry mechanism
// This is CRITICAL for preventing zombie bookings
func (s *QueueService) ScheduleBookingExpirationWithRetry(bookingID uint, ttlMinutes int, maxRetries int) error {
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := s.rabbitmq.PublishBookingExpiration(ctx, bookingID, ttlMinutes)
		cancel()

		if err == nil {
			if attempt > 1 {
				log.Printf("✓ Expiration scheduled for booking %d on attempt %d", bookingID, attempt)
			}
			return nil
		}

		lastErr = err
		log.Printf("⚠️ Attempt %d/%d: Failed to schedule expiration for booking %d: %v",
			attempt, maxRetries, bookingID, err)

		// Exponential backoff: wait before retry
		if attempt < maxRetries {
			backoff := time.Duration(attempt*attempt) * 100 * time.Millisecond
			time.Sleep(backoff)
		}
	}

	return fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

// StartPaymentProcessor starts the payment processor consumer
func (s *QueueService) StartPaymentProcessor(ctx context.Context, bookingSvc *BookingService) error {
	msgs, err := s.rabbitmq.ConsumeMessages()
	if err != nil {
		return fmt.Errorf("failed to start consuming messages: %w", err)
	}

	log.Println("Payment processor started, waiting for messages...")

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("Payment processor stopped")
				return
			case msg, ok := <-msgs:
				if !ok {
					log.Println("Message channel closed, stopping processor")
					return
				}

				// Process payment message
				s.processPaymentMessage(ctx, msg.Body, bookingSvc)

				// Acknowledge message
				if err := msg.Ack(false); err != nil {
					log.Printf("Failed to acknowledge message: %v", err)
				}
			}
		}
	}()

	return nil
}

// processPaymentMessage processes a payment message (simulated payment)
func (s *QueueService) processPaymentMessage(ctx context.Context, data []byte, bookingSvc *BookingService) {
	var request PaymentRequest
	if err := json.Unmarshal(data, &request); err != nil {
		log.Printf("Failed to unmarshal payment request: %v", err)
		return
	}

	log.Printf("Processing payment for booking ID: %d", request.BookingID)

	// Simulate payment processing time (2-5 seconds)
	processingTime := time.Duration(2+rand.Intn(4)) * time.Second
	time.Sleep(processingTime)

	// Simulate payment success (90% success rate for testing)
	paymentSuccess := rand.Float32() < 0.9

	if paymentSuccess {
		// Confirm the booking
		if err := bookingSvc.ConfirmBooking(ctx, request.BookingID); err != nil {
			log.Printf("Failed to confirm booking %d: %v", request.BookingID, err)
			return
		}
		log.Printf("Payment successful and booking %d confirmed", request.BookingID)
	} else {
		// Cancel the booking if payment fails
		if err := bookingSvc.CancelBooking(ctx, request.BookingID); err != nil {
			log.Printf("Failed to cancel booking %d: %v", request.BookingID, err)
			return
		}
		log.Printf("Payment failed and booking %d cancelled", request.BookingID)
	}
}

// NOTE: Old polling-based expiration checker removed.
// Now using RabbitMQ Dead Letter Exchange (DLX) for event-driven expiration.
// See expiration_service.go for the new implementation.
