# Testing Booking Expiration

## The Challenge

**Default Configuration:**
- Payment processing: **2-5 seconds**
- Expiration timeout: **15 minutes (900 seconds)**
- Payment success rate: **90%**

**Result:** Payment almost always completes before expiration!

**How do we test expiration?** Make expiration happen faster than payment.

---

## Solution: Short Timeout

Set timeout to 1 second (less than payment processing time):

### 1. Edit docker-compose.yml

```yaml
api:
  environment:
    PAYMENT_TIMEOUT_SECONDS: "1"  # 1 second instead of 900
```

### 2. Restart Services

```bash
docker-compose down
docker-compose up -d
sleep 30
./scripts/seed.sh
```

### 3. Test It

```bash
# Create booking
BOOKING=$(curl -s -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"event_id":1,"ticket_quantity":2}')

BOOKING_ID=$(echo $BOOKING | jq -r '.id')
echo "Created booking: $BOOKING_ID"

# Wait 5 seconds
sleep 5

# Check status
curl -s http://localhost:8080/api/bookings/$BOOKING_ID | jq '{id, status, cancelled_at}'
```

**Expected Result:**
```json
{
  "id": 1,
  "status": "CANCELLED",
  "cancelled_at": "2025-10-08T12:34:56Z"
}
```

### 4. Check Logs

```bash
docker-compose logs api | grep -E "(expired|Cancelled)"
```

**Expected:**
```
⏰ Processing expired booking ID: 1
✓ Cancelled expired booking 1 (tickets released)
```

---

## How It Works

**Timeline with 1-second timeout:**

```
T+0s:   Booking created (PENDING, expires in 1 second)
T+1s:   Booking EXPIRES → RabbitMQ DLX triggers
T+1s:   Expiration service cancels booking → CANCELLED ✅
T+3s:   Payment processor tries to confirm
        → Fails: "booking is not in pending status"
```

**Result:** Expiration wins! ✅

---

## Configuration Options

| Timeout | Use Case | Result |
|---------|----------|--------|
| **1 second** | Test expiration | Most bookings expire |
| **5 seconds** | Test race conditions | 50/50 expire vs confirm |
| **900 seconds** | Production default | Most bookings confirm |

### Change Timeout

Edit `docker-compose.yml`:
```yaml
PAYMENT_TIMEOUT_SECONDS: "1"    # 1 second
# or
PAYMENT_TIMEOUT_SECONDS: "5"    # 5 seconds  
# or
PAYMENT_TIMEOUT_SECONDS: "900"  # 15 minutes (production)
```

Then restart:
```bash
docker-compose down && docker-compose up -d
```

---

## Quick Test Script

```bash
#!/bin/bash
# Create booking and check if it expires

BOOKING_ID=$(curl -s -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"event_id":1,"ticket_quantity":2}' | jq -r '.id')

echo "Booking ID: $BOOKING_ID"
echo "Status immediately:"
curl -s http://localhost:8080/api/bookings/$BOOKING_ID | jq '.status'

echo "Waiting 5 seconds..."
sleep 5

echo "Status after 5 seconds:"
STATUS=$(curl -s http://localhost:8080/api/bookings/$BOOKING_ID | jq -r '.status')
echo $STATUS

if [ "$STATUS" = "CANCELLED" ]; then
  echo "✅ SUCCESS: Booking expired and was cancelled!"
else
  echo "⚠️ Booking was $STATUS (payment may have completed first)"
fi
```

---

## Troubleshooting

### Issue: Booking still gets confirmed

**Cause:** Payment completed faster than 1 second (rare but possible)

**Solution:** Payment takes 2-5 seconds, so with 1-second timeout, most will expire. If you need 100% expiration, disable payment processor temporarily:

```go
// cmd/api/main.go - comment out these lines:
// if err := queueService.StartPaymentProcessor(ctx, bookingService); err != nil {
//     log.Fatalf("Failed to start payment processor: %v", err)
// }
```

### Issue: Timeout not taking effect

**Cause:** Services not restarted

**Solution:**
```bash
docker-compose down
docker-compose up -d --build
```

---

## Summary

**To test expiration:**

1. Set `PAYMENT_TIMEOUT_SECONDS: "1"` in docker-compose.yml
2. Restart: `docker-compose down && docker-compose up -d`
3. Create booking
4. Wait 5 seconds
5. Check status → Should be **CANCELLED** ✅

**To return to normal:**

1. Set `PAYMENT_TIMEOUT_SECONDS: "900"` in docker-compose.yml  
2. Restart: `docker-compose down && docker-compose up -d`
