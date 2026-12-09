# WhatsApp Integration Guide

Complete guide to setting up and using WhatsApp Business API for notifications.

## Overview

The Mill Management System can send WhatsApp messages for:
- Lunch cancellations
- Payment reminders
- Other notifications

## Two Modes

### 1. Mock Mode (Development)
Messages are logged to database without sending real WhatsApp messages.

```env
WHATSAPP_MODE=mock
```

**Use for**:
- Local development
- Testing
- Staging/QA

**Behavior**:
- Messages stored in `whatsapp_messages` table with status = 'queued'
- No actual WhatsApp API calls
- View messages via `/admin/whatsapp/logs`

### 2. Real Mode (Production)
Messages are sent via official WhatsApp Business API.

```env
WHATSAPP_MODE=real
WHATSAPP_BUSINESS_ACCOUNT_ID=your_account_id
WHATSAPP_ACCESS_TOKEN=your_access_token
```

**Use for**:
- Production environment
- Real user notifications

---

## Mock Mode (Get Started Quickly)

### Setup
No additional setup needed. Just set:

```env
WHATSAPP_MODE=mock
```

### View Mock Messages

**Endpoint**: `GET /admin/whatsapp/logs`

```bash
curl -H "Authorization: Bearer <token>" \
  http://localhost:8080/api/v1/admin/whatsapp/logs
```

**Response**:
```json
{
  "success": true,
  "data": {
    "messages": [
      {
        "id": 1,
        "userId": 1,
        "phoneNumber": "919876543210",
        "messageType": "lunch_cancel",
        "content": "Your lunch cancelled due to: Doctor appointment",
        "status": "queued",
        "createdAt": "2026-12-09T10:30:45Z"
      }
    ]
  }
}
```

---

## Real Mode - WhatsApp Business API Setup

### Step 1: Get WhatsApp Business Account

1. Go to [WhatsApp Business Platform](https://business.facebook.com/)
2. Sign in with Meta/Facebook account
3. Create Business Account
4. Add WhatsApp Business Account

### Step 2: Create App

1. Go to [Meta for Developers](https://developers.facebook.com/)
2. Create new app
3. Select "Business" app type
4. Configure WhatsApp product

### Step 3: Get Credentials

#### Business Account ID
1. WhatsApp Manager → Account Tools → Account Details
2. Copy "WABA ID"

#### Access Token
1. WhatsApp Manager → API Setup
2. Generate token or use System User token
3. Token should have permissions:
   - `whatsapp_business_messaging`
   - `whatsapp_business_management`

### Step 4: Configure Environment

```env
WHATSAPP_MODE=real
WHATSAPP_BUSINESS_ACCOUNT_ID=1234567890123456
WHATSAPP_ACCESS_TOKEN=EAAmN5MjqZ1gBAOZCiRf7WZAsJYnI7AXtKqjJdNcVRH8ZATZBpZCE4BxKL...
WHATSAPP_API_VERSION=v18.0
```

### Step 5: Verify Phone Numbers

WhatsApp requires phone number verification:

1. Go to WhatsApp Manager
2. Phone Numbers section
3. Add numbers to send from
4. Verify via SMS/Call

---

## Implementation Details

### Supported Message Types

| Type | Usage | Example |
|------|-------|---------|
| `lunch_cancel` | Lunch cancellation | "Your lunch on 2026-12-09 cancelled" |
| `payment_reminder` | Payment due reminder | "Payment of ₹2000 due by 2026-12-15" |
| `other` | Custom messages | Any admin message |

### Message Format

**Lunch Cancellation**:
```
Your lunch on {DATE} has been cancelled.
Reason: {REASON}
```

**Payment Reminder**:
```
Payment reminder: ₹{AMOUNT} due for month {MONTH}
Payment method: {METHOD}
```

### API Endpoint

**Send WhatsApp Message** (Manual):

```bash
POST /api/v1/admin/whatsapp/send
```

**Request**:
```json
{
  "userId": 1,
  "message": "Your lunch cancelled due to: Doctor appointment",
  "messageType": "lunch_cancel"
}
```

**Response** (202 Accepted):
```json
{
  "success": true,
  "data": {
    "messageId": 123,
    "status": "queued",
    "createdAt": "2026-12-09T10:30:45Z"
  }
}
```

---

## Automatic Notifications

### Lunch Cancellation Flow

When user cancels lunch:

1. `POST /lunch/:id/cancel` with reason
2. System updates lunch_entry status
3. System creates WhatsApp message
4. If WHATSAPP_MODE=real: Message sent immediately
5. If WHATSAPP_MODE=mock: Message logged to database

```go
// Pseudocode
func CancelLunch(lunchID string, reason string) {
  // Update database
  lunch.Cancelled = true
  lunch.CancelledReason = reason
  db.Save(lunch)
  
  // Send notification
  if whatsappMode == "real" {
    whatsapp.Send(lunch.UserID, "Your lunch cancelled: " + reason)
  } else {
    db.CreateWhatsappMessage(lunch.UserID, reason)
  }
}
```

---

## Retry Logic

### Failed Message Handling

If message fails to send:

1. **First attempt**: Send immediately
2. **Retry 1**: After 60 seconds (exponential backoff)
3. **Retry 2**: After 120 seconds
4. **Retry 3**: After 240 seconds
5. **Max**: 3 retries (configurable)

### Configuration

```env
# Maximum retry attempts
WHATSAPP_RETRY_MAX_ATTEMPTS=3

# Initial delay between retries (seconds)
WHATSAPP_RETRY_DELAY_SECONDS=60

# Exponential backoff: delay * 2^(attempt-1)
# Attempt 1: 60s
# Attempt 2: 120s
# Attempt 3: 240s
```

### View Failed Messages

```bash
GET /admin/whatsapp/logs?status=failed
```

---

## Phone Number Format

### Accepted Formats

WhatsApp requires phone numbers in E.164 format:

| Country | Format | Example |
|---------|--------|---------|
| India | +91XXXXXXXXXX | +919876543210 |
| USA | +1XXXXXXXXXX | +12125551234 |
| UK | +44XXXXXXXXX | +442071838750 |

### Implementation

Phone numbers should be stored without formatting:

```
Database: 919876543210 (10 digits for India)
Sent to WhatsApp: +919876543210 (with country code)
```

---

## Testing

### Manual Test in Mock Mode

```bash
# 1. Cancel lunch to trigger WhatsApp
curl -X POST http://localhost:8080/api/v1/lunch/1/cancel \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"cancelledReason": "Doctor appointment"}'

# 2. View message logs
curl http://localhost:8080/api/v1/admin/whatsapp/logs \
  -H "Authorization: Bearer <token>"
```

### Manual Test in Real Mode

```bash
# Send test message
curl -X POST http://localhost:8080/api/v1/admin/whatsapp/send \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": 1,
    "message": "Test message",
    "messageType": "other"
  }'

# Check status
curl http://localhost:8080/api/v1/admin/whatsapp/logs \
  -H "Authorization: Bearer <token>"
```

---

## Troubleshooting

### "Invalid phone number"

```
Error: Invalid phone number format
```

**Solution**: Ensure phone number includes country code (+91 for India)

### "Unregistered phone number"

```
Error: Phone number not registered
```

**Solution**: 
- Register phone number in WhatsApp Business Account
- Wait for verification
- Ensure phone number is active

### "Authentication failed"

```
Error: Invalid access token
```

**Solution**:
- Verify WHATSAPP_ACCESS_TOKEN is correct
- Check token hasn't expired
- Regenerate token if needed

### "Rate limit exceeded"

```
Error: Too many messages sent
```

**Solution**:
- WhatsApp rate limits message sending
- Wait before retrying
- Batch messages if possible

---

## Best Practices

### 1. Validation
Always validate phone numbers before sending:

```go
// Valid phone number
func ValidatePhoneNumber(phone string) bool {
  // Should have country code
  // Should have minimum length
  // Should contain only digits
  return regexp.MustCompile(`^\+?[1-9]\d{1,14}$`).MatchString(phone)
}
```

### 2. Message Content
Keep messages concise and clear:

```
✅ Good: "Your lunch cancelled due to: Doctor appointment"
❌ Bad: "LUNCH CANCELLED!!! REASON: DOCTOR APPOINTMENT!!!"
```

### 3. Retry Strategy
Use exponential backoff for failed messages:

```
Retry 1: 60 seconds
Retry 2: 120 seconds
Retry 3: 240 seconds
```

### 4. Logging
Log all WhatsApp operations:

```go
log.Info("WhatsApp message sent",
  zap.String("message_id", msgID),
  zap.String("user_id", userID),
  zap.String("phone", phone),
)
```

---

## Switching Between Modes

### Development to Production

```env
# Development
WHATSAPP_MODE=mock

# Production
WHATSAPP_MODE=real
WHATSAPP_BUSINESS_ACCOUNT_ID=your_account_id
WHATSAPP_ACCESS_TOKEN=your_token
```

No code changes needed. Just update `.env` and restart server.

---

## Message Templates (Future)

WhatsApp supports template messages (pre-approved messages):

```
Template: lunch_cancelled
"Hi {name}, your lunch on {date} has been cancelled due to {reason}."

Template: payment_reminder
"Hi {name}, payment of ₹{amount} is due by {date}."
```

Benefits:
- Faster delivery
- Lower cost
- Higher reliability

Implementation: Future enhancement

---

**Next**: Learn about [Deployment](./DEPLOYMENT.md)
