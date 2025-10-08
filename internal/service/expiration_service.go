package service

import (
	"context"
	"encoding/json"
	"log"
	"ticket-booking/internal/queue"
)

// ExpirationService handles booking expiration logic
type ExpirationService struct {
	rabbitmq   *queue.RabbitMQ
	bookingSvc *BookingService
}

// NewExpirationService creates a new expiration service
func NewExpirationService(rabbitmq *queue.RabbitMQ, bookingSvc *BookingService) *ExpirationService {
	return &ExpirationService{
		rabbitmq:   rabbitmq,
		bookingSvc: bookingSvc,
	}
}

// StartExpirationProcessor starts processing expired bookings from RabbitMQ DLX
// This is EVENT-DRIVEN, not polling-based!
func (s *ExpirationService) StartExpirationProcessor(ctx context.Context) error {
	msgs, err := s.rabbitmq.ConsumeExpirationMessages()
	if err != nil {
		return err
	}

	log.Println("⏰ Expiration processor started (event-driven with RabbitMQ DLX)")

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("⏰ Expiration processor stopped")
				return
			case msg, ok := <-msgs:
				if !ok {
					log.Println("Expiration message channel closed")
					return
				}

				s.processExpiredBooking(ctx, msg.Body)

				// Acknowledge message
				if err := msg.Ack(false); err != nil {
					log.Printf("Failed to acknowledge expiration message: %v", err)
				}
			}
		}
	}()

	return nil
}

// processExpiredBooking processes a booking that has expired
func (s *ExpirationService) processExpiredBooking(ctx context.Context, data []byte) {
	var message queue.BookingExpirationMessage
	if err := json.Unmarshal(data, &message); err != nil {
		log.Printf("Failed to unmarshal expiration message: %v", err)
		return
	}

	log.Printf("⏰ Processing expired booking ID: %d", message.BookingID)

	// Get booking to check current status
	booking, err := s.bookingSvc.GetBookingByID(ctx, message.BookingID)
	if err != nil {
		log.Printf("Failed to get booking %d: %v", message.BookingID, err)
		return
	}

	// Only cancel if still in PENDING status
	// (might have been confirmed/cancelled already)
	if booking.Status != "PENDING" {
		log.Printf("Booking %d is no longer PENDING (status: %s), skipping cancellation",
			message.BookingID, booking.Status)
		return
	}

	// Cancel the expired booking
	if err := s.bookingSvc.CancelBooking(ctx, message.BookingID); err != nil {
		log.Printf("❌ Failed to cancel expired booking %d: %v", message.BookingID, err)
		return
	}

	log.Printf("✓ Cancelled expired booking %d (tickets released)", message.BookingID)
}
