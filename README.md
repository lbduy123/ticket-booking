# Event Ticket Booking System

A RESTful API for event ticket booking with **transaction safety** and **concurrency handling**. Built with Go, Gin, GORM, PostgreSQL, and RabbitMQ.

## 🎯 Features

- **Event Management**: Create, read, update, and delete events
- **User Management**: Simple user CRUD operations
- **Ticket Booking**: Book tickets with concurrency control
- **Payment Processing**: Async payment simulation via RabbitMQ
- **Auto-expiration**: Bookings expire after 15 minutes if not confirmed
- **Statistics**: Track tickets sold and revenue per event
- **Race Condition Prevention**: Uses pessimistic locking (SELECT FOR UPDATE)

## 🏗️ Architecture

### Concurrency Control Strategy

This system uses **pessimistic locking with row-level locks (SELECT FOR UPDATE)** to prevent race conditions during concurrent booking attempts.

**How it works:**

1. When a booking request arrives, the system starts a database transaction
2. It locks the event row using `SELECT FOR UPDATE`, preventing other transactions from reading or modifying it
3. It counts currently booked tickets (pending + confirmed) within the same transaction
4. It validates that enough tickets are available
5. If valid, creates the booking and commits the transaction
6. If invalid, rolls back the transaction

This approach ensures:
- **No overbooking**: Only one transaction can check and book tickets at a time
- **Data consistency**: All operations are atomic within a transaction
- **Proper race condition handling**: Even with high concurrent requests, the system maintains integrity

### Project Structure

```
ticket-booking/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   │   ├── config.go
│   │   └── database.go
│   ├── handler/                 # HTTP handlers (controllers)
│   │   ├── booking_handler.go
│   │   ├── event_handler.go
│   │   ├── user_handler.go
│   │   └── health_handler.go
│   ├── middleware/              # HTTP middleware
│   │   ├── cors.go
│   │   └── validation.go
│   ├── models/                  # Database models
│   │   ├── booking.go
│   │   ├── event.go
│   │   └── user.go
│   ├── queue/                   # RabbitMQ operations
│   │   └── rabbitmq.go
│   ├── repository/              # Data access layer
│   │   ├── booking_repository.go
│   │   ├── event_repository.go
│   │   └── user_repository.go
│   └── service/                 # Business logic layer
│       ├── booking_service.go
│       ├── booking_service_test.go
│       ├── event_service.go
│       ├── queue_service.go
│       └── user_service.go
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile                   # Docker build configuration
├── Makefile                     # Build and run commands
├── go.mod                       # Go module dependencies
└── README.md                    # This file
```

## 🚀 Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Make (optional, for convenience commands)

### Running with Docker (Recommended)

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd ticket-booking
   ```

2. **Start all services**:
   ```bash
   docker-compose up -d
   ```

   This will start:
   - PostgreSQL (port 5432)
   - RabbitMQ (port 5672, management UI on 15672)
   - API Server (port 8080)

3. **Check service health**:
   ```bash
   curl http://localhost:8080/health
   ```

4. **View logs**:
   ```bash
   docker-compose logs -f api
   ```

5. **Stop services**:
   ```bash
   docker-compose down
   ```

### Running Locally

1. **Start PostgreSQL and RabbitMQ**:
   ```bash
   docker-compose up -d postgres rabbitmq
   ```

2. **Set environment variables**:
   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=postgres
   export DB_NAME=ticket_booking
   export DB_SSLMODE=disable
   export RABBITMQ_URL=amqp://guest:guest@localhost:5672/
   export SERVER_PORT=8080
   export PAYMENT_TIMEOUT_MINUTES=15
   ```

3. **Run the application**:
   ```bash
   go run cmd/api/main.go
   ```

## 📚 API Documentation

Base URL: `http://localhost:8080/api`

### Health Check

```bash
GET /health
```

### Users

#### Create User
```bash
POST /api/users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com"
}
```

#### Get All Users
```bash
GET /api/users
```

#### Get User by ID
```bash
GET /api/users/{id}
```

#### Update User
```bash
PUT /api/users/{id}
Content-Type: application/json

{
  "name": "John Updated",
  "email": "john.updated@example.com"
}
```

#### Delete User
```bash
DELETE /api/users/{id}
```

### Events

#### Create Event
```bash
POST /api/events
Content-Type: application/json

{
  "name": "Rock Concert 2024",
  "description": "Amazing rock concert",
  "date_time": "2024-12-31T20:00:00Z",
  "total_tickets": 1000,
  "ticket_price": 99.99
}
```

#### Get All Events
```bash
GET /api/events
```

#### Get Event by ID
```bash
GET /api/events/{id}
```

#### Update Event
```bash
PUT /api/events/{id}
Content-Type: application/json

{
  "name": "Rock Concert 2024 - Updated",
  "description": "Updated description",
  "date_time": "2024-12-31T20:00:00Z",
  "total_tickets": 1200,
  "ticket_price": 89.99
}
```

#### Delete Event
```bash
DELETE /api/events/{id}
```

#### Get Event Statistics
```bash
GET /api/events/{id}/statistics
```

Response:
```json
{
  "event_id": 1,
  "event_name": "Rock Concert 2024",
  "total_tickets": 1000,
  "tickets_sold": 250,
  "estimated_revenue": 24997.50
}
```

### Bookings

#### Create Booking
```bash
POST /api/bookings
Content-Type: application/json

{
  "user_id": 1,
  "event_id": 1,
  "ticket_quantity": 5
}
```

Response:
```json
{
  "id": 1,
  "user_id": 1,
  "event_id": 1,
  "ticket_quantity": 5,
  "total_price": 499.95,
  "status": "PENDING",
  "expires_at": "2024-10-07T15:45:00Z",
  "created_at": "2024-10-07T15:30:00Z",
  "updated_at": "2024-10-07T15:30:00Z"
}
```

#### Get Booking by ID
```bash
GET /api/bookings/{id}
```

#### Get User's Bookings
```bash
GET /api/bookings?user_id={user_id}
```

#### Get Event's Bookings
```bash
GET /api/bookings/event?event_id={event_id}
```

#### Cancel Booking
```bash
POST /api/bookings/{id}/cancel
```

#### Confirm Booking (Manual)
```bash
POST /api/bookings/{id}/confirm
```

## 🧪 Testing

### Run All Tests
```bash
make test
```

Or:
```bash
go test -v -race ./...
```

### Run Tests with Coverage
```bash
make test-coverage
```

### Test Scenarios Covered

1. **Successful Booking Creation**: Tests normal booking flow
2. **Insufficient Tickets**: Tests error handling when not enough tickets
3. **Concurrent Bookings** ⭐: Tests race condition handling with 20 concurrent requests
4. **Booking Confirmation**: Tests payment confirmation flow
5. **Booking Cancellation**: Tests ticket release on cancellation
6. **Overbooking Prevention** ⭐: Tests that system never allows overbooking

**Important**: Tests require a running PostgreSQL instance. The tests will skip if the database is not available.

To run tests with Docker:
```bash
# Start test database
docker-compose up -d postgres

# Create test database
docker exec -it ticket_booking_db psql -U postgres -c "CREATE DATABASE ticket_booking_test;"

# Run tests
go test -v ./internal/service/...
```

## 🔧 Technical Implementation Details

### Database Schema

**Users Table**:
- `id` (Primary Key)
- `name`
- `email` (Unique)
- `created_at`, `updated_at`, `deleted_at`

**Events Table**:
- `id` (Primary Key)
- `name`
- `description`
- `date_time` (Indexed)
- `total_tickets`
- `ticket_price`
- `created_at`, `updated_at`, `deleted_at`

**Bookings Table**:
- `id` (Primary Key)
- `user_id` (Foreign Key, Indexed)
- `event_id` (Foreign Key, Indexed)
- `ticket_quantity`
- `total_price`
- `status` (PENDING, CONFIRMED, CANCELLED - Indexed)
- `expires_at` (Indexed)
- `confirmed_at`
- `cancelled_at`
- `created_at`, `updated_at`, `deleted_at`

### Indexes for Performance

- `idx_user_bookings`: Index on `user_id` for fast user booking lookups
- `idx_event_bookings`: Index on `event_id` for fast event booking lookups
- `idx_booking_status`: Index on `status` for filtering by booking status
- `idx_booking_expires`: Index on `expires_at` for expiration checker
- Index on `events.date_time` for chronological event queries

### Transaction Isolation

The system uses PostgreSQL's default `READ COMMITTED` isolation level with pessimistic locking:

```go
// Start transaction
tx := db.Begin()

// Lock event row
event := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&event, eventID)

// Check available tickets
bookedCount := tx.Model(&Booking{}).
    Where("event_id = ? AND status IN ?", eventID, []string{"PENDING", "CONFIRMED"}).
    Sum("ticket_quantity")

availableTickets := event.TotalTickets - bookedCount

// Validate and create booking
if availableTickets >= requestedQuantity {
    tx.Create(&booking)
    tx.Commit()
} else {
    tx.Rollback()
}
```

### Payment Processing Flow

1. **Booking Created**: Status = PENDING, expires_at = now + 15 minutes
2. **Message Sent to Queue**: RabbitMQ receives payment request
3. **Expiration Scheduled**: Message with 15-min TTL sent to DLX queue (event-driven!)
4. **Worker Processes Payment**: Simulates payment (2-5 seconds, 90% success rate)
5. **Success**: Booking status → CONFIRMED
6. **Failure or Timeout**: After 15 min, DLX consumer automatically cancels booking

### Background Workers

1. **Payment Processor**: Consumes messages from RabbitMQ and processes payments
2. **Expiration Processor**: Event-driven using RabbitMQ Dead Letter Exchange (DLX)
   - No polling! Messages automatically expire after 15 minutes
   - Zero database load for expiration checking
   - Sub-second latency after expiration
   - See `EXPIRATION_MECHANISM.md` for detailed explanation

## 🐛 Troubleshooting

### Database Connection Issues
```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# View PostgreSQL logs
docker-compose logs postgres

# Restart PostgreSQL
docker-compose restart postgres
```

### RabbitMQ Connection Issues
```bash
# Check if RabbitMQ is running
docker-compose ps rabbitmq

# Access RabbitMQ Management UI
open http://localhost:15672
# Username: guest, Password: guest

# View RabbitMQ logs
docker-compose logs rabbitmq
```

### API Not Responding
```bash
# Check API logs
docker-compose logs api

# Restart API
docker-compose restart api

# Check if port 8080 is already in use
lsof -i :8080
```

### Running Out of Tickets
```bash
# Reset database (WARNING: Deletes all data)
docker-compose down -v
docker-compose up -d
```

## 📊 Testing Concurrency

To test the concurrency handling, you can use tools like Apache Bench or hey:

```bash
# Install hey (HTTP load generator)
go install github.com/rakyll/hey@latest

# Create an event first (note the event ID)
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Stress Test Event",
    "description": "Testing concurrency",
    "date_time": "2024-12-31T20:00:00Z",
    "total_tickets": 50,
    "ticket_price": 10.00
  }'

# Create a user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com"
  }'

# Load test: 100 concurrent booking requests
# (Adjust user_id and event_id based on your data)
echo '{"user_id":1,"event_id":1,"ticket_quantity":1}' > booking.json

hey -n 100 -c 50 -m POST \
  -H "Content-Type: application/json" \
  -D booking.json \
  http://localhost:8080/api/bookings
```

Expected result: Only 50 bookings should succeed (matching total_tickets), rest should fail with "not enough tickets available".

## 🛠️ Development Commands

```bash
# Build the application
make build

# Run the application
make run

# Run tests
make test

# Run tests with coverage
make test-coverage

# Start Docker services
make docker-up

# Stop Docker services
make docker-down

# View Docker logs
make docker-logs

# Clean build artifacts
make clean
```

## 📝 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | PostgreSQL user | `postgres` |
| `DB_PASSWORD` | PostgreSQL password | `postgres` |
| `DB_NAME` | Database name | `ticket_booking` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `RABBITMQ_URL` | RabbitMQ connection URL | `amqp://guest:guest@localhost:5672/` |
| `SERVER_PORT` | API server port | `8080` |
| `PAYMENT_TIMEOUT_MINUTES` | Payment timeout in minutes | `15` |

## 📦 Dependencies

- **Gin**: Web framework
- **GORM**: ORM for database operations
- **PostgreSQL Driver**: Database driver
- **RabbitMQ (amqp091-go)**: Message queue client
- **Go Validator**: Input validation

## 🎓 Key Learnings

This project demonstrates:

1. **Pessimistic Locking**: Using `SELECT FOR UPDATE` to prevent race conditions
2. **Transaction Management**: Ensuring atomicity with proper rollback handling
3. **Async Processing**: Using message queues for background jobs
4. **Clean Architecture**: Separation of concerns (handlers, services, repositories)
5. **Testing Concurrent Systems**: Writing tests that verify race condition handling
6. **Containerization**: Packaging applications with Docker
7. **API Design**: RESTful endpoints with proper HTTP methods and status codes

## 📄 License

This project is created for educational purposes as part of a technical assessment.

## 👨‍💻 Author

Built with ❤️ using Go, Gin, GORM, PostgreSQL, and RabbitMQ.

