package models

import (
	"time"

	"gorm.io/gorm"
)

// Event represents an event that users can book tickets for
type Event struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"not null;size:255" json:"name" binding:"required"`
	Description  string         `gorm:"type:text" json:"description"`
	DateTime     time.Time      `gorm:"not null;index" json:"date_time" binding:"required"`
	TotalTickets int            `gorm:"not null;check:total_tickets >= 0" json:"total_tickets" binding:"required,min=0"`
	TicketPrice  float64        `gorm:"not null;type:decimal(10,2);check:ticket_price >= 0" json:"ticket_price" binding:"required,min=0"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName specifies the table name for Event model
func (Event) TableName() string {
	return "events"
}
