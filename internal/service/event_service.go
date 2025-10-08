package service

import (
	"context"
	"errors"
	"fmt"
	"ticket-booking/internal/models"
	"ticket-booking/internal/repository"

	"gorm.io/gorm"
)

// EventService handles business logic for events
type EventService struct {
	eventRepo   *repository.EventRepository
	bookingRepo *repository.BookingRepository
}

// NewEventService creates a new event service
func NewEventService(eventRepo *repository.EventRepository, bookingRepo *repository.BookingRepository) *EventService {
	return &EventService{
		eventRepo:   eventRepo,
		bookingRepo: bookingRepo,
	}
}

// CreateEvent creates a new event
func (s *EventService) CreateEvent(ctx context.Context, event *models.Event) error {
	return s.eventRepo.Create(ctx, event)
}

// GetEventByID retrieves an event by ID
func (s *EventService) GetEventByID(ctx context.Context, id uint) (*models.Event, error) {
	event, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, err
	}
	return event, nil
}

// GetAllEvents retrieves all events
func (s *EventService) GetAllEvents(ctx context.Context) ([]models.Event, error) {
	return s.eventRepo.GetAll(ctx)
}

// UpdateEvent updates an event
func (s *EventService) UpdateEvent(ctx context.Context, id uint, updatedEvent *models.Event) error {
	event, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("event not found")
		}
		return err
	}

	// Update fields
	event.Name = updatedEvent.Name
	event.Description = updatedEvent.Description
	event.DateTime = updatedEvent.DateTime
	event.TotalTickets = updatedEvent.TotalTickets
	event.TicketPrice = updatedEvent.TicketPrice

	return s.eventRepo.Update(ctx, event)
}

// DeleteEvent deletes an event
func (s *EventService) DeleteEvent(ctx context.Context, id uint) error {
	// Check if event exists
	_, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("event not found")
		}
		return err
	}

	return s.eventRepo.Delete(ctx, id)
}

// EventStatistics represents statistics for an event
type EventStatistics struct {
	EventID          uint    `json:"event_id"`
	EventName        string  `json:"event_name"`
	TotalTickets     int     `json:"total_tickets"`
	TicketsSold      int     `json:"tickets_sold"`
	TicketsBooked    int     `json:"tickets_booked"`
	EstimatedRevenue float64 `json:"estimated_revenue"`
}

// GetEventStatistics retrieves statistics for an event
func (s *EventService) GetEventStatistics(ctx context.Context, eventID uint) (*EventStatistics, error) {
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, err
	}

	// Count confirmed tickets (sold)
	ticketsSold, err := s.bookingRepo.CountConfirmedTicketsByEventID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to count sold tickets: %w", err)
	}

	// Calculate revenue from confirmed bookings
	revenue, err := s.bookingRepo.CalculateTotalRevenue(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate revenue: %w", err)
	}

	return &EventStatistics{
		EventID:          event.ID,
		EventName:        event.Name,
		TotalTickets:     event.TotalTickets,
		TicketsSold:      ticketsSold,
		EstimatedRevenue: revenue,
	}, nil
}
