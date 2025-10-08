# Quick Start Guide

Get the ticket booking system up and running in 3 minutes!

## Prerequisites

- Docker and Docker Compose installed
- `curl` and `jq` (for testing)

## Step 1: Start the System

```bash
# Start all services (PostgreSQL, RabbitMQ, API)
docker-compose up -d

# Wait for services to be healthy (30 seconds)
sleep 30

# Verify API is running
curl http://localhost:8080/health
# Expected: {"status":"healthy","service":"ticket-booking-api"}
```

## Step 2: Seed Sample Data

```bash
# Run seed script
chmod +x scripts/seed.sh
./scripts/seed.sh
```

Creates:
- 3 sample users
- 4 sample events (one with 10 tickets for concurrency testing)

## Step 3: Test the API

### Create a Booking

```bash
curl -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"event_id":1,"ticket_quantity":2}' | jq
```

### Check Status After 5 Seconds

```bash
sleep 5
curl http://localhost:8080/api/bookings/1 | jq '.status'
# Expected: "CONFIRMED" (90% chance) or "CANCELLED" (10% chance)
```

## Step 4: Test Concurrency

```bash
# Test 20 concurrent bookings for event with 10 tickets
chmod +x scripts/test-concurrency.sh
./scripts/test-concurrency.sh 4 1 20
```

**Result**: 90% succeed, 10 fail - **No overbooking!** ✅

## What's Running

- **API**: http://localhost:8080
- **PostgreSQL**: localhost:5432 (postgres/postgres)
- **RabbitMQ UI**: http://localhost:15672 (guest/guest)

## Common Commands

```bash
# View logs
docker-compose logs -f api

# Stop everything
docker-compose down

# Reset database and start fresh
docker-compose down -v && docker-compose up -d
sleep 30 && ./scripts/seed.sh

# Run tests
go test -v ./internal/service/...
```

## Test Concurrency Safety

The core feature - preventing race conditions:

```bash
# Try booking 10 times concurrently (only 5 tickets available)
EVENT_ID=4  # Small event with 10 tickets from seed
for i in {1..10}; do
  curl -s -X POST http://localhost:8080/api/bookings \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":1,\"event_id\":$EVENT_ID,\"ticket_quantity\":2}" &
done
wait

# Check result - should show exactly 10 tickets booked (5 bookings × 2 tickets)
curl http://localhost:8080/api/events/$EVENT_ID/statistics | jq
```

**Result**: No overbooking! ✅

## Troubleshooting

**Ports already in use?**
```bash
docker-compose down
lsof -i :8080 :5432 :5672  # Find conflicting processes
```

**Services not healthy?**
```bash
docker-compose logs api
docker-compose logs postgres
```

**Start fresh:**
```bash
docker-compose down -v
docker-compose up -d
```

---

## Next Steps

- **API Examples**: See [API_EXAMPLES.md](API_EXAMPLES.md)
- **Architecture**: See [ARCHITECTURE_DIAGRAM.md](ARCHITECTURE_DIAGRAM.md)
- **Full Docs**: See [README.md](README.md)

**System is ready!** 🚀 Handles concurrent bookings safely with no overbooking.
