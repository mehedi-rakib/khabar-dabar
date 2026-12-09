# Architecture Overview

This document describes the overall architecture, design patterns, and system structure of the Mill Management API.

## System Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                      Client Layer                                │
│            (React Native Mobile + Web Admin)                    │
└──────────────────────────┬──────────────────────────────────────┘
                           │
                    HTTP/HTTPS (REST)
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                    API Layer (Gin)                               │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │  Middleware (Auth, Logging, CORS, Error Handling)         │ │
│  └────────────────────────────────────────────────────────────┘ │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │  Route Handlers (Auth, Users, Lunch, Pricing, Payments)   │ │
│  └────────────────────────────────────────────────────────────┘ │
└──────────────────────────┬──────────────────────────────────────┘
                           │
        ┌──────────────────┼──────────────────┐
        │                  │                  │
┌───────▼────────┐ ┌──────▼──────┐ ┌────────▼────────┐
│ Business Logic │ │ Data Access │ │ External APIs  │
│   (Services)   │ │  (GORM ORM) │ │ (WhatsApp)      │
└────────────────┘ └──────┬──────┘ └────────┬────────┘
                          │                 │
        ┌─────────────────┴─────────────────┤
        │                                   │
┌───────▼──────────┐             ┌──────────▼──────────┐
│    MySQL         │             │  WhatsApp API /     │
│   Database       │             │  External Scheduler │
└──────────────────┘             └─────────────────────┘
```

## Project Structure

```
mill-management-api/
├── cmd/
│   └── server/
│       └── main.go                    # Application entry point
│
├── internal/
│   ├── config/
│   │   └── config.go                  # Configuration management
│   │
│   ├── models/
│   │   ├── user.go                    # User, Role models
│   │   ├── lunch.go                   # Lunch entry, Pricing models
│   │   ├── payment.go                 # Payment, WhatsApp message models
│   │   └── common.go                  # Shared types
│   │
│   ├── middleware/
│   │   ├── auth.go                    # JWT authentication middleware
│   │   ├── rbac.go                    # Role-based access control
│   │   ├── logging.go                 # Request logging
│   │   ├── error.go                   # Error handling middleware
│   │   └── cors.go                    # CORS configuration
│   │
│   ├── handlers/
│   │   ├── auth.go                    # Auth endpoints (register, login)
│   │   ├── user.go                    # User management endpoints
│   │   ├── lunch.go                   # Lunch management endpoints
│   │   ├── pricing.go                 # Pricing management endpoints
│   │   ├── payment.go                 # Payment tracking endpoints
│   │   ├── health.go                  # Health check endpoint
│   │   └── routes.go                  # Route registration
│   │
│   ├── service/
│   │   ├── auth_service.go            # Authentication business logic
│   │   ├── user_service.go            # User management logic
│   │   ├── lunch_service.go           # Lunch tracking logic
│   │   ├── pricing_service.go         # Pricing calculations
│   │   ├── payment_service.go         # Payment calculations
│   │   └── whatsapp_service.go        # WhatsApp integration
│   │
│   ├── repository/
│   │   ├── user_repo.go               # User database queries
│   │   ├── lunch_repo.go              # Lunch database queries
│   │   ├── pricing_repo.go            # Pricing database queries
│   │   ├── payment_repo.go            # Payment database queries
│   │   ├── whatsapp_repo.go           # WhatsApp message queries
│   │   └── db.go                      # Database connection setup
│   │
│   └── auth/
│       ├── jwt.go                     # JWT token generation/validation
│       └── password.go                # Password hashing/verification
│
├── pkg/
│   ├── whatsapp/
│   │   ├── client.go                  # WhatsApp API client
│   │   └── mock.go                    # Mock implementation for testing
│   │
│   └── utils/
│       ├── errors.go                  # Custom error types
│       ├── validators.go              # Input validation helpers
│       └── helpers.go                 # Common utility functions
│
├── migrations/
│   ├── 001_init_schema.sql            # Initial database schema
│   ├── 002_add_indexes.sql            # Add database indexes
│   └── 003_seed_data.sql              # Seed roles and default data
│
├── tests/
│   ├── integration/
│   │   ├── auth_test.go               # Auth workflow tests
│   │   ├── lunch_test.go              # Lunch feature tests
│   │   └── payment_test.go            # Payment feature tests
│   │
│   └── unit/
│       ├── service_test.go            # Service layer tests
│       └── repository_test.go         # Repository layer tests
│
├── Dockerfile                         # Docker image definition
├── docker-compose.yml                 # Multi-container setup
├── go.mod                             # Go module definition
├── go.sum                             # Dependency checksums
├── .env.example                       # Example environment variables
├── .gitignore                         # Git ignore rules
├── README.md                          # Project README
└── docs/                              # Documentation folder
```

## Layered Architecture

The system follows a **4-layer architecture pattern**:

### 1. Handler Layer (HTTP)
- Receives HTTP requests from clients
- Validates request input
- Calls service layer
- Returns HTTP responses

**File**: `internal/handlers/`

### 2. Service Layer (Business Logic)
- Core business logic implementation
- Calculations and validations
- Calls repository layer
- Coordinates complex operations

**File**: `internal/service/`

### 3. Repository Layer (Data Access)
- Database queries using GORM
- Abstracts database implementation
- Returns models to service layer
- No business logic

**File**: `internal/repository/`

### 4. Model Layer (Data)
- Defines data structures
- Database models with GORM tags
- API request/response DTOs

**File**: `internal/models/`

### Example Flow: Create Lunch Entry

```
Client Request
      ↓
Handler (handlers/lunch.go)
  - Parse request
  - Validate input
  - Call service
      ↓
Service (service/lunch_service.go)
  - Business logic
  - Calculate pricing
  - Call repository
      ↓
Repository (repository/lunch_repo.go)
  - Database query
  - Return model
      ↓
Service (continued)
  - Additional logic
  - Return result
      ↓
Handler (continued)
  - Format response
  - Return to client
      ↓
Client Response
```

## Authentication Flow

```
1. User submits login credentials
   ↓
2. Handler validates email/password format
   ↓
3. Service calls repository to find user
   ↓
4. Service compares password hash
   ↓
5. Service generates JWT token
   ↓
6. Handler returns token to client
   ↓
7. Client stores token locally
   ↓
8. Client includes token in Authorization header
   ↓
9. Middleware validates JWT
   ↓
10. Middleware extracts user role from claims
    ↓
11. Handler processes request with user context
```

## Role-Based Access Control (RBAC)

```
Request with JWT Token
      ↓
Auth Middleware
  - Parse JWT
  - Extract claims
  - Validate token
      ↓
RBAC Middleware
  - Extract role from claims
  - Check endpoint permissions
  - Verify role allows action
      ↓
Permission Check
  - Admin: All endpoints
  - Manager: Read team data
  - Staff: Personal data only
      ↓
Handler
  - Process request
  - Return data based on role
```

## Database Schema Relationships

```
┌─────────────────┐
│     users       │
├─────────────────┤
│ id (PK)         │
│ email (UNIQUE)  │
│ role            │◄─────┐
│ active          │      │
│ ...             │      │
└────────┬────────┘      │
         │               │
         │        ┌──────┴────────┐
         │        │               │
         │   ┌────▼────────┐  ┌───▼─────────┐
         │   │   roles     │  │   pricing   │
         │   ├─────────────┤  ├─────────────┤
         │   │ id (PK)     │  │ id (PK)     │
         │   │ name        │  │ name        │
         │   │ permissions │  │ price       │
         │   └─────────────┘  │ set_by_id ◄─┘
         │                    └─────────────┘
         │
    ┌────┴────────────────────┬─────────────────┐
    │                         │                 │
┌───▼──────────────┐  ┌──────▼─────────┐  ┌────▼─────────────┐
│ lunch_entries    │  │   payments     │  │ whatsapp_messages│
├──────────────────┤  ├────────────────┤  ├──────────────────┤
│ id (PK)          │  │ id (PK)        │  │ id (PK)          │
│ user_id (FK)     │  │ user_id (FK)   │  │ user_id (FK)     │
│ date             │  │ month_year     │  │ phone_number     │
│ lunch_price      │  │ total_amount   │  │ message_type     │
│ cancelled        │  │ paid_amount    │  │ content          │
│ ...              │  │ payment_method │  │ status           │
└──────────────────┘  │ ...            │  │ ...              │
                      └────────────────┘  └──────────────────┘
```

## Key Design Patterns

### 1. Repository Pattern
- Abstract database operations
- Easy to test with mocks
- Switch database without changing service layer

### 2. Service Pattern
- Centralize business logic
- Reuse across handlers
- Easy to unit test

### 3. Middleware Pattern
- Cross-cutting concerns (auth, logging, CORS)
- Applied to all requests
- Clean separation of concerns

### 4. Dependency Injection
- Inject dependencies via function parameters
- Loose coupling between layers
- Easy to mock in tests

### 5. Error Handling
- Custom error types in `pkg/utils/errors.go`
- Middleware catches and formats errors
- Consistent error responses

## Workflow Examples

### Daily Lunch Creation Workflow

```
External Scheduler (Cron Job)
      ↓
POST /api/v1/admin/lunch-automation/create
      ↓
Handler validates authorization token
      ↓
Service: lunch_service.CreateDailyLunches()
  - Get all active users
  - Get current pricing
  - For each user:
    - Check if lunch already created for today
    - Create lunch_entry
    - Log to database
      ↓
Repository: Create multiple lunch entries
      ↓
Return created count to scheduler
```

### Lunch Cancellation Workflow

```
Staff User
      ↓
POST /api/v1/lunch/:id/cancel
  - Request: { cancelled_reason: "Doctor appointment" }
      ↓
Auth Middleware: Verify JWT
      ↓
Handler: Validate user owns lunch entry
      ↓
Service: lunch_service.CancelLunch()
  - Update lunch_entry.cancelled = true
  - Set cancelled_at timestamp
  - If reason provided:
    - Prepare WhatsApp message
    - Call WhatsApp service
    - Queue message in database
      ↓
WhatsApp Service
  - If WHATSAPP_MODE=mock: Log message
  - If WHATSAPP_MODE=real: Send via API
  - Retry on failure
      ↓
Return success response
```

### Monthly Payment Calculation

```
External Scheduler (End of Month)
      ↓
POST /api/v1/payments/calculate
      ↓
Service: payment_service.CalculateMonthlyBills()
  - Get all active users
  - For each user:
    - Query lunch_entries for the month
    - Count non-cancelled entries
    - Get current pricing
    - Calculate: count × price
    - Create/update payments record
    - Set status = pending
      ↓
Repository: Batch update payments table
      ↓
Return billing report
```

## Scalability Considerations

### Database
- Indexes on frequently queried columns (user_id, date, month_year)
- Partitioning lunch_entries by date for large datasets
- Connection pooling via GORM

### API
- Rate limiting (future enhancement)
- Caching for pricing and roles
- Pagination on list endpoints

### External Services
- WhatsApp message queue with retry logic
- Exponential backoff for API failures
- Local logging as fallback

---

**Next**: Review [Database Schema](./DATABASE.md) for detailed table structure.
