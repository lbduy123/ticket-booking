package repository

import (
	"context"
	"ticket-booking/internal/models"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BookingRepository handles database operations for bookings
type BookingRepository struct {
	db *gorm.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

// Create creates a new booking
func (r *BookingRepository) Create(ctx context.Context, tx *gorm.DB, booking *models.Booking) error {
	return tx.WithContext(ctx).Create(booking).Error
}

// GetByID retrieves a booking by ID
func (r *BookingRepository) GetByID(ctx context.Context, id uint) (*models.Booking, error) {
	var booking models.Booking
	if err := r.db.WithContext(ctx).Preload("User").Preload("Event").First(&booking, id).Error; err != nil {
		return nil, err
	}
	return &booking, nil
}

// GetByIDForUpdate retrieves a booking by ID with row-level lock
func (r *BookingRepository) GetByIDForUpdate(ctx context.Context, tx *gorm.DB, id uint) (*models.Booking, error) {
	var booking models.Booking
	if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&booking, id).Error; err != nil {
		return nil, err
	}
	return &booking, nil
}

// GetByUserID retrieves all bookings for a user
func (r *BookingRepository) GetByUserID(ctx context.Context, userID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	if err := r.db.WithContext(ctx).
		Preload("Event").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

// GetByEventID retrieves all bookings for an event
func (r *BookingRepository) GetByEventID(ctx context.Context, eventID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("event_id = ?", eventID).
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

// GetExpiredPendingBookings retrieves all expired pending bookings
func (r *BookingRepository) GetExpiredPendingBookings(ctx context.Context) ([]models.Booking, error) {
	var bookings []models.Booking
	now := time.Now()
	if err := r.db.WithContext(ctx).
		Where("status = ? AND expires_at IS NOT NULL AND expires_at < ?", models.BookingStatusPending, now).
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

// Update updates a booking
func (r *BookingRepository) Update(ctx context.Context, tx *gorm.DB, booking *models.Booking) error {
	return tx.WithContext(ctx).Save(booking).Error
}

// UpdateStatus updates booking status
func (r *BookingRepository) UpdateStatus(ctx context.Context, tx *gorm.DB, id uint, status models.BookingStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}

	if status == models.BookingStatusConfirmed {
		now := time.Now()
		updates["confirmed_at"] = &now
		updates["expires_at"] = nil
	} else if status == models.BookingStatusCancelled {
		now := time.Now()
		updates["cancelled_at"] = &now
	}

	return tx.WithContext(ctx).Model(&models.Booking{}).Where("id = ?", id).Updates(updates).Error
}

// CountConfirmedTicketsByEventID counts total confirmed tickets for an event
func (r *BookingRepository) CountConfirmedTicketsByEventID(ctx context.Context, eventID uint) (int, error) {
	var total int64
	if err := r.db.WithContext(ctx).
		Model(&models.Booking{}).
		Where("event_id = ? AND status = ?", eventID, models.BookingStatusConfirmed).
		Select("COALESCE(SUM(ticket_quantity), 0)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return int(total), nil
}

// CountPendingAndConfirmedTicketsByEventID counts total pending + confirmed tickets for an event
// This is used during booking to check available tickets
// Note: Excludes expired PENDING bookings to prevent artificial scarcity
func (r *BookingRepository) CountPendingAndConfirmedTicketsByEventID(ctx context.Context, tx *gorm.DB, eventID uint) (int, error) {
	var total int64
	now := time.Now()

	// Count CONFIRMED bookings (always count) + PENDING bookings that haven't expired yet
	// This prevents expired but not-yet-cancelled bookings from reducing availability
	if err := tx.WithContext(ctx).
		Model(&models.Booking{}).
		Where(`event_id = ? AND (
			status = ? OR 
			(status = ? AND (expires_at IS NULL OR expires_at > ?))
		)`,
			eventID,
			models.BookingStatusConfirmed,
			models.BookingStatusPending,
			now,
		).
		Select("COALESCE(SUM(ticket_quantity), 0)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return int(total), nil
}

// CalculateTotalRevenue calculates total revenue for an event from confirmed bookings
func (r *BookingRepository) CalculateTotalRevenue(ctx context.Context, eventID uint) (float64, error) {
	var revenue float64
	if err := r.db.WithContext(ctx).
		Model(&models.Booking{}).
		Where("event_id = ? AND status = ?", eventID, models.BookingStatusConfirmed).
		Select("COALESCE(SUM(total_price), 0)").
		Scan(&revenue).Error; err != nil {
		return 0, err
	}
	return revenue, nil
}

// BeginTx starts a new transaction
func (r *BookingRepository) BeginTx(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Begin()
}
