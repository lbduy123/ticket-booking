package service

import (
	"context"
	"log"
	"time"
)

// FallbackExpirationService provides a safety net for bookings that failed to schedule in RabbitMQ
// This is a lightweight checker that only runs periodically as a backup
type FallbackExpirationService struct {
	bookingSvc *BookingService
}

// NewFallbackExpirationService creates a new fallback expiration service
func NewFallbackExpirationService(bookingSvc *BookingService) *FallbackExpirationService {
	return &FallbackExpirationService{
		bookingSvc: bookingSvc,
	}
}

// StartFallbackChecker starts a lightweight fallback checker
// This is NOT the primary expiration mechanism (that's RabbitMQ DLX)
// This is a SAFETY NET for edge cases where RabbitMQ scheduling fails
func (s *FallbackExpirationService) StartFallbackChecker(ctx context.Context, checkInterval time.Duration) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	log.Printf("🛡️ Fallback expiration checker started (safety net, interval: %v)", checkInterval)
	log.Println("   Primary mechanism is RabbitMQ DLX - this only catches edge cases")

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("🛡️ Fallback expiration checker stopped")
				return
			case <-ticker.C:
				s.checkAndHandleFallbackExpirations(ctx)
			}
		}
	}()
}

// checkAndHandleFallbackExpirations checks for expired bookings and handles them
// This should rarely find anything if RabbitMQ DLX is working properly
func (s *FallbackExpirationService) checkAndHandleFallbackExpirations(ctx context.Context) {
	expiredBookings, err := s.bookingSvc.bookingRepo.GetExpiredPendingBookings(ctx)
	if err != nil {
		log.Printf("⚠️ Fallback checker: Error getting expired bookings: %v", err)
		return
	}

	if len(expiredBookings) == 0 {
		// This is the EXPECTED case - RabbitMQ DLX is handling everything
		return
	}

	// If we find any, it means RabbitMQ DLX missed them (rare)
	log.Printf("🛡️ Fallback checker found %d expired bookings (RabbitMQ DLX may have missed these)", len(expiredBookings))

	for _, booking := range expiredBookings {
		// Calculate how late we are
		if booking.ExpiresAt != nil {
			delay := time.Since(*booking.ExpiresAt)
			log.Printf("   Booking %d expired %v ago - cancelling now", booking.ID, delay.Round(time.Second))
		}

		if err := s.bookingSvc.CancelBooking(ctx, booking.ID); err != nil {
			log.Printf("   ❌ Failed to cancel expired booking %d: %v", booking.ID, err)
			continue
		}
		log.Printf("   ✓ Cancelled booking %d (fallback mechanism)", booking.ID)
	}
}
