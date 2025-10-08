package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	// Expiration queue setup
	ExpirationQueue       = "booking_expiration_queue"
	ExpirationDLXExchange = "booking_expiration_dlx"
	ExpirationDLXQueue    = "booking_expiration_dlx_queue"
)

// BookingExpirationMessage represents a booking expiration message
type BookingExpirationMessage struct {
	BookingID uint      `json:"booking_id"`
	CreatedAt time.Time `json:"created_at"`
}

// SetupExpirationQueue sets up the expiration queue with DLX and TTL
func (r *RabbitMQ) SetupExpirationQueue() error {
	// 1. Declare Dead Letter Exchange (DLX)
	err := r.channel.ExchangeDeclare(
		ExpirationDLXExchange, // name
		"direct",              // type
		true,                  // durable
		false,                 // auto-deleted
		false,                 // internal
		false,                 // no-wait
		nil,                   // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare DLX exchange: %w", err)
	}

	// 2. Declare Dead Letter Queue (where expired messages go)
	_, err = r.channel.QueueDeclare(
		ExpirationDLXQueue, // name
		true,               // durable
		false,              // delete when unused
		false,              // exclusive
		false,              // no-wait
		nil,                // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare DLX queue: %w", err)
	}

	// 3. Bind DLX queue to DLX exchange
	err = r.channel.QueueBind(
		ExpirationDLXQueue,    // queue name
		ExpirationDLXQueue,    // routing key
		ExpirationDLXExchange, // exchange
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind DLX queue: %w", err)
	}

	// 4. Declare main expiration queue with DLX configuration
	// Messages that expire in this queue will be automatically routed to the DLX
	_, err = r.channel.QueueDeclare(
		ExpirationQueue, // name
		true,            // durable
		false,           // delete when unused
		false,           // exclusive
		false,           // no-wait
		amqp.Table{
			"x-dead-letter-exchange":    ExpirationDLXExchange, // Route expired messages here
			"x-dead-letter-routing-key": ExpirationDLXQueue,    // With this routing key
		},
	)
	if err != nil {
		return fmt.Errorf("failed to declare expiration queue: %w", err)
	}

	log.Println("✓ Expiration queue with DLX configured successfully")
	return nil
}

// PublishBookingExpiration publishes a booking expiration message with TTL
func (r *RabbitMQ) PublishBookingExpiration(ctx context.Context, bookingID uint, ttlMinutes int) error {
	message := BookingExpirationMessage{
		BookingID: bookingID,
		CreatedAt: time.Now(),
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal expiration message: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Calculate TTL in milliseconds
	ttlMs := ttlMinutes * 60 * 1000

	err = r.channel.PublishWithContext(
		ctx,
		"",              // exchange (use default)
		ExpirationQueue, // routing key (queue name)
		false,           // mandatory
		false,           // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         data,
			Timestamp:    time.Now(),
			Expiration:   fmt.Sprintf("%d", ttlMs), // TTL in milliseconds as string
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish expiration message: %w", err)
	}

	log.Printf("📅 Scheduled expiration check for booking %d in %d minutes", bookingID, ttlMinutes)
	return nil
}

// ConsumeExpirationMessages consumes expired booking messages from the DLX queue
func (r *RabbitMQ) ConsumeExpirationMessages() (<-chan amqp.Delivery, error) {
	// Set QoS
	err := r.channel.Qos(
		1,     // prefetch count
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := r.channel.Consume(
		ExpirationDLXQueue, // queue - consume from the DLX queue
		"",                 // consumer
		false,              // auto-ack
		false,              // exclusive
		false,              // no-local
		false,              // no-wait
		nil,                // args
	)
	if err != nil {
		return nil, fmt.Errorf("failed to register expiration consumer: %w", err)
	}

	log.Println("✓ Expiration consumer started, listening for expired bookings...")
	return msgs, nil
}
