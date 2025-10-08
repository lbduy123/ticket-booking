#!/bin/bash

# Seed script to populate the database with sample data for testing

API_URL="http://localhost:8080/api"

echo "🌱 Seeding database with sample data..."
echo ""

# Create users
echo "Creating users..."
USER1=$(curl -s -X POST "$API_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice Johnson",
    "email": "alice@example.com"
  }')
echo "✓ Created user: Alice Johnson"

USER2=$(curl -s -X POST "$API_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Bob Smith",
    "email": "bob@example.com"
  }')
echo "✓ Created user: Bob Smith"

USER3=$(curl -s -X POST "$API_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Carol Williams",
    "email": "carol@example.com"
  }')
echo "✓ Created user: Carol Williams"

echo ""

# Create events
echo "Creating events..."

EVENT1=$(curl -s -X POST "$API_URL/events" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Rock Concert 2024",
    "description": "Amazing rock concert featuring top bands",
    "date_time": "2024-12-31T20:00:00Z",
    "total_tickets": 1000,
    "ticket_price": 99.99
  }')
echo "✓ Created event: Rock Concert 2024 (1000 tickets @ $99.99)"

EVENT2=$(curl -s -X POST "$API_URL/events" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Tech Conference 2024",
    "description": "Annual technology conference with industry leaders",
    "date_time": "2024-11-15T09:00:00Z",
    "total_tickets": 500,
    "ticket_price": 299.00
  }')
echo "✓ Created event: Tech Conference 2024 (500 tickets @ $299.00)"

EVENT3=$(curl -s -X POST "$API_URL/events" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Comedy Night",
    "description": "Stand-up comedy with famous comedians",
    "date_time": "2024-10-25T19:00:00Z",
    "total_tickets": 200,
    "ticket_price": 49.99
  }')
echo "✓ Created event: Comedy Night (200 tickets @ $49.99)"

EVENT4=$(curl -s -X POST "$API_URL/events" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Small Exclusive Event",
    "description": "Limited seats available - perfect for testing concurrency",
    "date_time": "2024-10-20T18:00:00Z",
    "total_tickets": 10,
    "ticket_price": 25.00
  }')
echo "✓ Created event: Small Exclusive Event (10 tickets @ $25.00) - Good for concurrency testing"

echo ""
echo "✅ Database seeded successfully!"
echo ""
echo "📊 Summary:"
echo "  - 3 Users created"
echo "  - 4 Events created"
echo ""
echo "🧪 To test the API:"
echo "  1. List all events:    curl http://localhost:8080/api/events"
echo "  2. List all users:     curl http://localhost:8080/api/users"
echo "  3. Create a booking:   curl -X POST http://localhost:8080/api/bookings \\"
echo "                              -H 'Content-Type: application/json' \\"
echo "                              -d '{\"user_id\":1,\"event_id\":4,\"ticket_quantity\":2}'"
echo "  4. View statistics:    curl http://localhost:8080/api/events/4/statistics"
echo ""
echo "🔥 To test concurrency, try booking event #4 simultaneously from multiple terminals!"

