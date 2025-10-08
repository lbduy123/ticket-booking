#!/bin/bash

# Script to test concurrent booking attempts
# This simulates multiple users trying to book tickets simultaneously

API_URL="http://localhost:8080/api"
EVENT_ID=${1:-4}  # Default to event 4 (the small event with 10 tickets)
USER_ID=${2:-1}   # Default to user 1
CONCURRENT_REQUESTS=${3:-20}  # Number of concurrent requests to make

echo "🔥 Testing Concurrent Booking Scenario"
echo "========================================"
echo "Event ID: $EVENT_ID"
echo "User ID: $USER_ID"
echo "Concurrent Requests: $CONCURRENT_REQUESTS"
echo ""

# Get event details first
echo "📋 Fetching event details..."
EVENT_DETAILS=$(curl -s "$API_URL/events/$EVENT_ID")
echo "$EVENT_DETAILS" | jq '.'
echo ""

# Function to make a booking request
make_booking() {
    local request_num=$1
    local response=$(curl -s -X POST "$API_URL/bookings" \
        -H "Content-Type: application/json" \
        -d "{\"user_id\":$USER_ID,\"event_id\":$EVENT_ID,\"ticket_quantity\":1}" \
        -w "\n%{http_code}")
    
    local body=$(echo "$response" | head -n -1)
    local http_code=$(echo "$response" | tail -n 1)
    
    if [ "$http_code" -eq 201 ]; then
        echo "✓ Request #$request_num: SUCCESS"
    else
        local error=$(echo "$body" | jq -r '.error' 2>/dev/null || echo "Unknown error")
        echo "✗ Request #$request_num: FAILED - $error"
    fi
}

echo "🚀 Sending $CONCURRENT_REQUESTS concurrent booking requests..."
echo ""

# Make concurrent requests
for i in $(seq 1 $CONCURRENT_REQUESTS); do
    make_booking $i &
done

# Wait for all background jobs to complete
wait

echo ""
echo "⏳ Waiting for all requests to complete..."
sleep 2

echo ""
echo "📊 Final Statistics:"
curl -s "$API_URL/events/$EVENT_ID/statistics" | jq '.'

echo ""
echo "📝 All Bookings for Event:"
curl -s "$API_URL/bookings/event?event_id=$EVENT_ID" | jq 'length' | xargs echo "Total bookings created:"

echo ""
echo "✅ Concurrency test completed!"
echo ""
echo "Expected behavior:"
echo "  - Only the number of available tickets should be booked successfully"
echo "  - Remaining requests should fail with 'not enough tickets available'"
echo "  - No overbooking should occur"

