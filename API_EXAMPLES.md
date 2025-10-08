# API Examples

Complete curl examples for all endpoints.

## Base URL: `http://localhost:8080`

## Health Check

```bash
curl http://localhost:8080/health
# Response: {"status":"healthy","service":"ticket-booking-api"}
```

---

## User Endpoints

### 1. Create User

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john.doe@example.com"
  }'
```

### 2. Get All Users

```bash
curl http://localhost:8080/api/users
```

### 3. Get User by ID

```bash
curl http://localhost:8080/api/users/1
```

### 4. Update User

```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated",
    "email": "john.updated@example.com"
  }'
```

### 5. Delete User

```bash
curl -X DELETE http://localhost:8080/api/users/1
```

---

## Event Endpoints

### 1. Create Event

```bash
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Rock Concert 2024",
    "description": "An amazing rock concert featuring top bands",
    "date_time": "2024-12-31T20:00:00Z",
    "total_tickets": 1000,
    "ticket_price": 99.99
  }'
```

### 2. Get All Events

```bash
curl http://localhost:8080/api/events
```

### 3. Get Event by ID

```bash
curl http://localhost:8080/api/events/1
```

### 4. Update Event

```bash
curl -X PUT http://localhost:8080/api/events/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Rock Concert 2024 - Updated",
    "description": "Updated description",
    "date_time": "2024-12-31T21:00:00Z",
    "total_tickets": 1200,
    "ticket_price": 89.99
  }'
```

### 5. Delete Event

```bash
curl -X DELETE http://localhost:8080/api/events/1
```

### 6. Get Event Statistics

```bash
curl http://localhost:8080/api/events/1/statistics
```

Expected response:
```json
{
  "event_id": 1,
  "event_name": "Rock Concert 2024",
  "total_tickets": 1000,
  "tickets_sold": 150,
  "estimated_revenue": 14998.50
}
```

---

## Booking Endpoints

### 1. Create Booking

```bash
curl -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "event_id": 1,
    "ticket_quantity": 5
  }'
```

Expected response:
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
  "updated_at": "2024-10-07T15:30:00Z",
  "user": {
    "id": 1,
    "name": "John Doe",
    "email": "john.doe@example.com"
  },
  "event": {
    "id": 1,
    "name": "Rock Concert 2024",
    "description": "An amazing rock concert",
    "date_time": "2024-12-31T20:00:00Z",
    "total_tickets": 1000,
    "ticket_price": 99.99
  }
}
```

### 2. Get Booking by ID

```bash
curl http://localhost:8080/api/bookings/1
```

### 3. Get User's Bookings

```bash
curl "http://localhost:8080/api/bookings?user_id=1"
```

### 4. Get Event's Bookings

```bash
curl "http://localhost:8080/api/bookings/event?event_id=1"
```

### 5. Cancel Booking

```bash
curl -X POST http://localhost:8080/api/bookings/1/cancel
```

Expected response:
```json
{
  "message": "Booking cancelled successfully"
}
```

### 6. Confirm Booking (Manual)

```bash
curl -X POST http://localhost:8080/api/bookings/1/confirm
```

Expected response:
```json
{
  "message": "Booking confirmed successfully"
}
```

---

## Complete Workflow Example

Here's a complete workflow to test the system:

```bash
# 1. Create a user
USER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Test User", "email": "test@example.com"}')
USER_ID=$(echo $USER_RESPONSE | jq -r '.id')
echo "Created user with ID: $USER_ID"

# 2. Create an event
EVENT_RESPONSE=$(curl -s -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Event",
    "description": "Testing the system",
    "date_time": "2024-12-31T20:00:00Z",
    "total_tickets": 100,
    "ticket_price": 50.00
  }')
EVENT_ID=$(echo $EVENT_RESPONSE | jq -r '.id')
echo "Created event with ID: $EVENT_ID"

# 3. Create a booking
BOOKING_RESPONSE=$(curl -s -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d "{\"user_id\": $USER_ID, \"event_id\": $EVENT_ID, \"ticket_quantity\": 5}")
BOOKING_ID=$(echo $BOOKING_RESPONSE | jq -r '.id')
echo "Created booking with ID: $BOOKING_ID"

# 4. Check booking status
echo "Booking details:"
curl -s http://localhost:8080/api/bookings/$BOOKING_ID | jq .

# 5. Check event statistics
echo "Event statistics:"
curl -s http://localhost:8080/api/events/$EVENT_ID/statistics | jq .
```

---

## Testing Concurrency

### Test 1: Sequential Bookings (Should All Succeed)

```bash
# Create event with 10 tickets
EVENT=$(curl -s -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Small Event",
    "description": "Testing",
    "date_time": "2024-12-31T20:00:00Z",
    "total_tickets": 10,
    "ticket_price": 25.00
  }')
EVENT_ID=$(echo $EVENT | jq -r '.id')

# Book 5 times sequentially (should all succeed)
for i in {1..5}; do
  curl -X POST http://localhost:8080/api/bookings \
    -H "Content-Type: application/json" \
    -d "{\"user_id\": 1, \"event_id\": $EVENT_ID, \"ticket_quantity\": 1}"
  echo ""
done
```

### Test 2: Concurrent Bookings (Should Prevent Overbooking)

```bash
# Use the test-concurrency.sh script
./scripts/test-concurrency.sh $EVENT_ID 1 20
```

This will:
- Send 20 concurrent booking requests
- Only 10 should succeed (matching available tickets)
- 10 should fail with "not enough tickets available"

### Test 3: Verify No Overbooking

```bash
# Check final statistics
curl http://localhost:8080/api/events/$EVENT_ID/statistics | jq .

# Verify tickets_booked is exactly equal to total_tickets
```

---

## Error Scenarios

### 1. Booking Non-existent Event

```bash
curl -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "event_id": 99999,
    "ticket_quantity": 1
  }'
```

Expected response:
```json
{
  "error": "event not found"
}
```

### 2. Booking More Tickets Than Available

```bash
curl -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "event_id": 1,
    "ticket_quantity": 10000
  }'
```

Expected response:
```json
{
  "error": "not enough tickets available: requested 10000, available X"
}
```

### 3. Invalid Input (Missing Required Field)

```bash
curl -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "ticket_quantity": 5
  }'
```

Expected response:
```json
{
  "error": "Key: 'CreateBookingRequest.EventID' Error:Field validation for 'EventID' failed on the 'required' tag"
}
```

### 4. Cancelling Already Confirmed Booking

```bash
# First confirm a booking
curl -X POST http://localhost:8080/api/bookings/1/confirm

# Then try to cancel it
curl -X POST http://localhost:8080/api/bookings/1/cancel
```

Expected response:
```json
{
  "error": "cannot cancel confirmed booking"
}
```

---

## Payment Processing

Bookings are automatically processed:
1. Created with `PENDING` status
2. Payment simulated (2-5 sec, 90% success)
3. Status → `CONFIRMED` or `CANCELLED`

```bash
# Create and watch status change
BOOKING_ID=$(curl -s -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"event_id":1,"ticket_quantity":2}' | jq -r '.id')

echo "Status: $(curl -s http://localhost:8080/api/bookings/$BOOKING_ID | jq -r '.status')"
sleep 5
echo "After 5s: $(curl -s http://localhost:8080/api/bookings/$BOOKING_ID | jq -r '.status')"
```

---

## Monitoring

### RabbitMQ UI
```
http://localhost:15672 (guest/guest)
```
View `payment_queue` to see messages.

### Application Logs
```bash
docker-compose logs -f api
```

### Cleanup
```bash
# Reset everything
docker-compose down -v && docker-compose up -d
sleep 30 && ./scripts/seed.sh
```
