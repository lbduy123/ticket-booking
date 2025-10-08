package models

import (
	"time"

	"gorm.io/gorm"
)

// BookingStatus represents the status of a booking
type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "PENDING"
	BookingStatusConfirmed BookingStatus = "CONFIRMED"
	BookingStatusCancelled BookingStatus = "CANCELLED"
)

// Booking represents a ticket booking
type Booking struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	UserID         uint           `gorm:"not null;index:idx_user_bookings" json:"user_id" binding:"required"`
	EventID        uint           `gorm:"not null;index:idx_event_bookings" json:"event_id" binding:"required"`
	TicketQuantity int            `gorm:"not null;check:ticket_quantity > 0" json:"ticket_quantity" binding:"required,min=1"`
	TotalPrice     float64        `gorm:"not null;type:decimal(10,2)" json:"total_price"`
	Status         BookingStatus  `gorm:"not null;type:varchar(20);default:'PENDING';index:idx_booking_status" json:"status"`
	ExpiresAt      *time.Time     `gorm:"index:idx_booking_expires" json:"expires_at,omitempty"`
	ConfirmedAt    *time.Time     `json:"confirmed_at,omitempty"`
	CancelledAt    *time.Time     `json:"cancelled_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	User  User  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"user,omitempty"`
	Event Event `gorm:"foreignKey:EventID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"event,omitempty"`
}

// TableName specifies the table name for Booking model
func (Booking) TableName() string {
	return "bookings"
}

// IsExpired checks if the booking has expired
func (b *Booking) IsExpired() bool {
	if b.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*b.ExpiresAt)
}
