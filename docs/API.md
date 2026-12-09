# API Documentation

Complete REST API endpoints reference for the Mill Management System.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

All endpoints (except `/auth/login` and `/auth/register`) require a JWT token in the `Authorization` header:

```
Authorization: Bearer <your_jwt_token>
```

## Response Format

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { /* response data */ },
  "timestamp": "2026-12-09T10:30:45Z"
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error description",
  "error": "ERROR_CODE",
  "timestamp": "2026-12-09T10:30:45Z"
}
```

---

## Authentication Endpoints

### 1. Register User

**Endpoint**: `POST /auth/register`  
**Access**: Admin only (or first-time setup)  
**Rate Limit**: 10/hour

Create a new user account.

**Request**:
```json
{
  "name": "John Doe",
  "email": "john@mill.com",
  "phone": "9876543210",
  "password": "SecurePassword123",
  "role": "staff"
}
```

**Response** (201 Created):
```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@mill.com",
    "phone": "9876543210",
    "role": "staff",
    "createdAt": "2026-12-09T10:30:45Z"
  }
}
```

**Errors**:
- `400` - Invalid input (missing/invalid fields)
- `409` - Email already exists
- `403` - Insufficient permissions

---

### 2. Login

**Endpoint**: `POST /auth/login`  
**Access**: Public  
**Rate Limit**: 20/hour

User login and token generation.

**Request**:
```json
{
  "email": "john@mill.com",
  "password": "SecurePassword123"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refreshToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expiresIn": 86400,
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@mill.com",
      "role": "staff"
    }
  }
}
```

**Errors**:
- `400` - Missing credentials
- `401` - Invalid email/password
- `429` - Rate limit exceeded

---

### 3. Refresh Token

**Endpoint**: `POST /auth/refresh`  
**Access**: Authenticated users  

Get a new access token using refresh token.

**Request**:
```json
{
  "refreshToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expiresIn": 86400
  }
}
```

---

### 4. Logout

**Endpoint**: `POST /auth/logout`  
**Access**: Authenticated users  

Invalidate current token.

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

---

## User Management Endpoints

### 5. List Users

**Endpoint**: `GET /users`  
**Access**: Admin, Manager  
**Query Parameters**:
- `page` (default: 1)
- `limit` (default: 10, max: 100)
- `role` (filter: admin, manager, staff)
- `active` (filter: true, false)

Get all users with pagination and filtering.

**Request**:
```
GET /api/v1/users?page=1&limit=20&role=staff&active=true
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "users": [
      {
        "id": 1,
        "name": "John Doe",
        "email": "john@mill.com",
        "phone": "9876543210",
        "role": "staff",
        "active": true,
        "createdAt": "2026-12-09T10:30:45Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 45,
      "totalPages": 3
    }
  }
}
```

---

### 6. Get User Details

**Endpoint**: `GET /users/:id`  
**Access**: User (own) or Admin

Get specific user information.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@mill.com",
    "phone": "9876543210",
    "role": "staff",
    "active": true,
    "createdAt": "2026-12-09T10:30:45Z",
    "updatedAt": "2026-12-09T10:30:45Z"
  }
}
```

---

### 7. Update User

**Endpoint**: `PUT /users/:id`  
**Access**: User (own) or Admin  

Update user information.

**Request**:
```json
{
  "name": "John Updated",
  "phone": "9876543211"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "John Updated",
    "phone": "9876543211",
    "updatedAt": "2026-12-09T11:30:45Z"
  }
}
```

---

### 8. Deactivate User

**Endpoint**: `DELETE /users/:id`  
**Access**: Admin only  

Soft delete (deactivate) a user.

**Response** (200 OK):
```json
{
  "success": true,
  "message": "User deactivated successfully"
}
```

---

## Lunch Management Endpoints

### 9. Get Today's Lunch

**Endpoint**: `GET /lunch/today`  
**Access**: Authenticated users  

Get lunch status for today.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "id": 123,
    "userId": 1,
    "date": "2026-12-09",
    "lunchTaken": true,
    "lunchPrice": 100.00,
    "cancelled": false,
    "paymentStatus": "pending",
    "createdAt": "2026-12-09T08:00:00Z"
  }
}
```

---

### 10. Get Monthly Lunch History

**Endpoint**: `GET /lunch/month`  
**Access**: Authenticated users  
**Query Parameters**:
- `month` (format: 2026-12, default: current month)
- `userId` (admin/manager can filter other users)

Get lunch history for a month.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "month": "2026-12",
    "userId": 1,
    "entries": [
      {
        "id": 123,
        "date": "2026-12-01",
        "lunchTaken": true,
        "lunchPrice": 100.00,
        "cancelled": false,
        "paymentStatus": "pending"
      }
    ],
    "summary": {
      "totalDays": 22,
      "lunchCount": 20,
      "cancelledCount": 2,
      "totalAmount": 2000.00
    }
  }
}
```

---

### 11. Cancel Lunch Entry

**Endpoint**: `POST /lunch/:id/cancel`  
**Access**: User (own) or Admin  

Cancel a lunch entry and send WhatsApp notification.

**Request**:
```json
{
  "cancelledReason": "Doctor appointment"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "id": 123,
    "cancelled": true,
    "cancelledReason": "Doctor appointment",
    "cancelledAt": "2026-12-09T10:30:45Z",
    "whatsappMessageId": 456
  }
}
```

---

### 12. Get Lunch Report (Admin)

**Endpoint**: `GET /lunch/report`  
**Access**: Admin, Manager  
**Query Parameters**:
- `startDate` (format: 2026-12-01)
- `endDate` (format: 2026-12-31)
- `userId` (optional filter)

Get lunch data report for analysis.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "period": {
      "startDate": "2026-12-01",
      "endDate": "2026-12-31"
    },
    "summary": {
      "totalStaff": 50,
      "totalLunches": 1000,
      "totalCancellations": 50,
      "totalAmount": 100000.00
    },
    "byUser": [
      {
        "userId": 1,
        "userName": "John Doe",
        "lunchCount": 20,
        "cancellationCount": 2,
        "totalAmount": 2000.00
      }
    ]
  }
}
```

---

## Pricing Management Endpoints

### 13. Get Pricing Configuration

**Endpoint**: `GET /admin/pricing`  
**Access**: Admin, Manager  

Get current pricing configuration.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "pricing": [
      {
        "id": 1,
        "name": "staff_lunch",
        "price": 100.00,
        "effectiveDate": "2026-12-01",
        "active": true,
        "setByAdminId": 1
      },
      {
        "id": 2,
        "name": "guest_mill",
        "price": 150.00,
        "effectiveDate": "2026-12-01",
        "active": true,
        "setByAdminId": 1
      }
    ]
  }
}
```

---

### 14. Create/Update Pricing

**Endpoint**: `POST /admin/pricing`  
**Access**: Admin only  

Set or update meal pricing.

**Request**:
```json
{
  "name": "staff_lunch",
  "price": 110.00,
  "effectiveDate": "2026-12-15"
}
```

**Response** (201 Created):
```json
{
  "success": true,
  "data": {
    "id": 3,
    "name": "staff_lunch",
    "price": 110.00,
    "effectiveDate": "2026-12-15",
    "active": true
  }
}
```

---

### 15. Get Pricing History

**Endpoint**: `GET /admin/pricing/history`  
**Access**: Admin  
**Query Parameters**:
- `name` (filter by pricing type)

View all pricing changes.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "name": "staff_lunch",
    "history": [
      {
        "id": 1,
        "price": 100.00,
        "effectiveDate": "2026-12-01",
        "setByAdmin": "Admin User",
        "createdAt": "2026-12-01T09:00:00Z"
      },
      {
        "id": 3,
        "price": 110.00,
        "effectiveDate": "2026-12-15",
        "setByAdmin": "Admin User",
        "createdAt": "2026-12-10T14:00:00Z"
      }
    ]
  }
}
```

---

## Automatic Lunch Creation Endpoints

### 16. Create Daily Lunch Entries

**Endpoint**: `POST /admin/lunch-automation/create`  
**Access**: Admin only or System Token  

Trigger creation of daily lunch entries for all staff.

**Request** (Optional):
```json
{
  "date": "2026-12-10"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "date": "2026-12-10",
    "entriesCreated": 45,
    "entriesSkipped": 2,
    "message": "Daily lunch entries created"
  }
}
```

---

### 17. Check Automation Status

**Endpoint**: `GET /admin/lunch-automation/status`  
**Access**: Admin  

Check if daily lunch has been created.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "date": "2026-12-09",
    "createdAt": "2026-12-09T08:00:00Z",
    "entriesCount": 45,
    "status": "completed"
  }
}
```

---

## Payment Endpoints

### 18. Get User Payment Status

**Endpoint**: `GET /payments/user/:userId`  
**Access**: User (own) or Admin  
**Query Parameters**:
- `month` (format: 2026-12, default: current month)

Get payment status for a specific user.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "userId": 1,
    "userName": "John Doe",
    "month": "2026-12",
    "totalAmount": 2000.00,
    "paidAmount": 500.00,
    "remainingAmount": 1500.00,
    "status": "partial",
    "paymentMethod": "cash",
    "paymentDate": "2026-12-05T14:00:00Z",
    "notes": "Partial payment received"
  }
}
```

---

### 19. Get Payment Report

**Endpoint**: `GET /payments/report`  
**Access**: Admin, Manager  
**Query Parameters**:
- `month` (format: 2026-12, default: current month)
- `status` (filter: pending, partial, paid)

Get payment summary report.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "month": "2026-12",
    "summary": {
      "totalStaff": 50,
      "pending": 30,
      "partial": 15,
      "paid": 5,
      "totalBilled": 500000.00,
      "totalCollected": 150000.00
    },
    "byStatus": [
      {
        "userId": 1,
        "userName": "John Doe",
        "totalAmount": 2000.00,
        "paidAmount": 500.00,
        "status": "partial"
      }
    ]
  }
}
```

---

### 20. Calculate Monthly Payments

**Endpoint**: `POST /payments/calculate`  
**Access**: Admin only  

Calculate/recalculate monthly billing for all staff.

**Request** (Optional):
```json
{
  "month": "2026-12",
  "recalculate": true
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "month": "2026-12",
    "recordsCalculated": 45,
    "recordsUpdated": 3,
    "totalBilled": 500000.00,
    "message": "Monthly billing calculated"
  }
}
```

---

### 21. Update Payment Status

**Endpoint**: `PUT /payments/:id`  
**Access**: Admin only  

Update payment status and payment method.

**Request**:
```json
{
  "paidAmount": 1500.00,
  "status": "paid",
  "paymentMethod": "transfer",
  "paymentDate": "2026-12-09T16:30:00Z",
  "notes": "Bank transfer received"
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "id": 123,
    "status": "paid",
    "paidAmount": 1500.00,
    "paymentMethod": "transfer",
    "paymentDate": "2026-12-09T16:30:00Z",
    "updatedAt": "2026-12-09T16:35:00Z"
  }
}
```

---

### 22. Bulk Update Payments

**Endpoint**: `POST /payments/bulk-update`  
**Access**: Admin only  

Update multiple payments at once.

**Request**:
```json
{
  "updates": [
    {
      "id": 123,
      "status": "paid",
      "paidAmount": 2000.00
    },
    {
      "id": 124,
      "status": "partial",
      "paidAmount": 500.00
    }
  ]
}
```

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "recordsUpdated": 2,
    "recordsSuccessful": 2,
    "recordsFailed": 0
  }
}
```

---

## WhatsApp Endpoints

### 23. Send WhatsApp Message (Manual)

**Endpoint**: `POST /admin/whatsapp/send`  
**Access**: Admin only  

Manually send WhatsApp message to user.

**Request**:
```json
{
  "userId": 1,
  "message": "Your lunch for tomorrow has been updated",
  "messageType": "other"
}
```

**Response** (202 Accepted):
```json
{
  "success": true,
  "data": {
    "messageId": 456,
    "userId": 1,
    "phoneNumber": "919876543210",
    "status": "queued",
    "createdAt": "2026-12-09T10:30:45Z"
  }
}
```

---

### 24. Get WhatsApp Message Logs

**Endpoint**: `GET /admin/whatsapp/logs`  
**Access**: Admin  
**Query Parameters**:
- `status` (filter: queued, sent, failed)
- `messageType` (filter by type)
- `page` (default: 1)
- `limit` (default: 50)

View WhatsApp message audit trail.

**Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "messages": [
      {
        "id": 456,
        "userId": 1,
        "userName": "John Doe",
        "phoneNumber": "919876543210",
        "messageType": "lunch_cancel",
        "content": "Your lunch cancelled",
        "status": "sent",
        "retryCount": 0,
        "sentAt": "2026-12-09T10:35:45Z",
        "createdAt": "2026-12-09T10:30:45Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 50,
      "total": 234
    }
  }
}
```

---

## Health Check

### 25. Health Check Endpoint

**Endpoint**: `GET /health`  
**Access**: Public  

API health status.

**Response** (200 OK):
```json
{
  "status": "ok",
  "version": "1.0.0",
  "timestamp": "2026-12-09T10:30:45Z",
  "database": "connected",
  "uptime": 3600
}
```

---

## Common Error Codes

| Code | Message | Meaning |
|------|---------|---------|
| 400 | Bad Request | Invalid request data |
| 401 | Unauthorized | Missing or invalid JWT |
| 403 | Forbidden | Insufficient permissions |
| 404 | Not Found | Resource doesn't exist |
| 409 | Conflict | Resource already exists (e.g., duplicate email) |
| 429 | Rate Limited | Too many requests |
| 500 | Internal Server Error | Server error |

---

**Next**: Learn about [Authentication & RBAC](./AUTHENTICATION.md)
