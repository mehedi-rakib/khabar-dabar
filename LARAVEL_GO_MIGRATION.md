# Laravel Go Migration - Complete Guide

**Status**: Phase 1 Complete - Foundation Ready  
**Database**: Connected to 77.216.158.124/khabar_dabar  
**Server**: Running on http://localhost:8000

---

## ✅ What's Done

### Models (models/user.go)
- ✅ User (with RBAC: role, permissions, active, phone)
- ✅ LunchEntry  
- ✅ Pricing
- ✅ Payment
- ✅ WhatsAppMessage

### Database Migrations
- ✅ lunch_entries table
- ✅ pricing table
- ✅ payments table
- ✅ whatsapp_messages table
- ✅ User RBAC fields

---

## 📝 Next Steps - API Handlers

### 1. Create Auth Handler
**File**: `handlers/auth/auth.go`

```go
package auth

import (
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/response"
	"go.laravel.com/validation"
	"go.laravel.com/web"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Name     string `validate:"required,min=2"`
	Email    string `validate:"required,email"`
	Phone    string `validate:"required,min=10"`
	Password string `validate:"required,min=8"`
	Role     string `validate:"required,oneof=admin manager staff"`
}

type LoginRequest struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required"`
}

func Register(r *web.Request) web.Response {
	var req RegisterRequest
	if err := r.Validate(&req); err != nil {
		return response.Json(r, http.StatusUnprocessableEntity, map[string]any{
			"errors": validation.Messages(err),
		})
	}

	// Check if email exists
	var existingUser models.User
	if err := db.Query(r.Context(), &existingUser, "SELECT id FROM users WHERE email = ?", req.Email); err == nil {
		return response.Json(r, http.StatusBadRequest, map[string]any{
			"error": "Email already registered",
		})
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return response.Json(r, http.StatusInternalServerError, map[string]any{
			"error": "Failed to hash password",
		})
	}

	// Create user
	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hash),
		Role:     req.Role,
		Active:   true,
	}

	if err := db.Query(r.Context(), &user, "INSERT INTO users (name, email, phone, password, role, active) VALUES (?, ?, ?, ?, ?, ?) RETURNING id", 
		user.Name, user.Email, user.Phone, user.Password, user.Role, user.Active); err != nil {
		return response.Json(r, http.StatusInternalServerError, map[string]any{
			"error": "Failed to create user",
		})
	}

	return response.Json(r, http.StatusCreated, map[string]any{
		"user": user,
	})
}

func Login(r *web.Request) web.Response {
	var req LoginRequest
	if err := r.Validate(&req); err != nil {
		return response.Json(r, http.StatusUnprocessableEntity, map[string]any{
			"errors": validation.Messages(err),
		})
	}

	// Find user by email
	var user models.User
	if err := db.Query(r.Context(), &user, "SELECT id, name, email, password, role, active FROM users WHERE email = ?", req.Email); err != nil {
		return response.Json(r, http.StatusUnauthorized, map[string]any{
			"error": "Invalid credentials",
		})
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return response.Json(r, http.StatusUnauthorized, map[string]any{
			"error": "Invalid credentials",
		})
	}

	// Create session
	if err := auth.Login(r, &user); err != nil {
		return response.Json(r, http.StatusInternalServerError, map[string]any{
			"error": "Failed to create session",
		})
	}

	return response.Json(r, http.StatusOK, map[string]any{
		"user": user,
	})
}
```

### 2. Create Resource Handlers

**File**: `handlers/lunch/lunch.go`
- Index: List lunch entries
- Store: Create lunch entry
- Cancel: Cancel lunch entry

**File**: `handlers/pricing/pricing.go`
- Index: List pricing
- Store: Create pricing (admin only)
- Update: Update pricing (admin only)

**File**: `handlers/payment/payment.go`
- Index: List payments
- Show: Get payment details
- Update: Update payment status

### 3. Setup API Routes

**File**: `routes/api.go`

```go
package routes

import (
	"go.laravel.com/routing"
	"app/handlers/auth"
)

func API(route routing.Router) {
	route.Post("/auth/register", auth.Register)
	route.Post("/auth/login", auth.Login)
	
	route.Middleware("auth").Group(func(route routing.Router) {
		// Lunch routes
		route.Get("/lunch", lunch.Index)
		route.Post("/lunch", lunch.Store)
		route.Post("/lunch/:id/cancel", lunch.Cancel)
		
		// Pricing routes (admin only)
		route.Middleware("admin").Group(func(route routing.Router) {
			route.Get("/pricing", pricing.Index)
			route.Post("/pricing", pricing.Store)
			route.Put("/pricing/:id", pricing.Update)
		})
		
		// Payment routes
		route.Get("/payments", payment.Index)
		route.Get("/payments/:id", payment.Show)
		route.Put("/payments/:id", payment.Update)
	})
}
```

---

## 🚀 To Complete Migration

1. **Create handlers** for each resource (Auth, Lunch, Pricing, Payment)
2. **Add routes** in routes/api.go
3. **Create middleware** for RBAC (admin, manager checks)
4. **Run migrations**: `laravel migrate`
5. **Start server**: `laravel serve --port=8000`
6. **Test endpoints** with Postman/curl

---

## 📋 Endpoint List

### Auth
- `POST /auth/register` - Register user
- `POST /auth/login` - Login user

### Lunch (Auth required)
- `GET /lunch` - List lunch entries
- `GET /lunch/:id` - Get lunch entry
- `POST /lunch` - Create lunch entry
- `POST /lunch/:id/cancel` - Cancel lunch entry

### Pricing (Admin only)
- `GET /pricing` - List pricing
- `POST /pricing` - Create pricing
- `PUT /pricing/:id` - Update pricing

### Payments (Auth required)
- `GET /payments` - List payments
- `GET /payments/:id` - Get payment
- `PUT /payments/:id` - Update payment

### Admin
- `POST /lunch-automation/create` - Create auto lunch entries
- `GET /lunch/report` - Lunch report

---

## 📊 Database Schema Summary

```
users (RBAC)
├── id, name, email, phone
├── password_hash, role
├── permissions (JSON)
├── active
└── timestamps

lunch_entries
├── id, user_id, date
├── lunch_taken, lunch_price
├── cancelled, cancelled_reason, cancelled_at
├── payment_status
└── timestamps

pricing
├── id, name, price
├── effective_date, active
├── set_by_admin_id
└── timestamps

payments
├── id, user_id, month_year
├── total_amount, paid_amount
├── status, payment_method
├── payment_date, notes
└── timestamps

whatsapp_messages
├── id, user_id, phone_number
├── message_type, content
├── status, retry_count, retry_at
├── sent_at, error_message
└── timestamps
```

---

## 🔐 RBAC Roles

**Admin**: users:*, pricing:*, lunch:*, payments:*, admin:*  
**Manager**: users:read, lunch:read_team, payments:read_team  
**Staff**: lunch:own, payments:own

---

## ✨ Key Files Created

- ✅ models/user.go - All 5 models
- ✅ database/migrations/* - 4 migrations + RBAC update
- 📝 handlers/auth/auth.go - Auth logic (create next)
- 📝 handlers/lunch/lunch.go - Lunch logic (create next)
- 📝 handlers/pricing/pricing.go - Pricing logic (create next)
- 📝 handlers/payment/payment.go - Payment logic (create next)
- 📝 routes/api.go - API routes (update next)

---

## 🎯 Final Steps

1. Copy the Auth handler code above
2. Create lunch, pricing, payment handlers following same pattern
3. Update routes/api.go with the routes
4. Run: `laravel migrate`
5. Test with: `curl -X POST http://localhost:8000/auth/login`

---

## 💾 Next: Push to Git

```bash
cd /Users/azanwholesale/Projects/khabar-dabar/khabar-dabar-go
git add .
git commit -m "Laravel Go migration: models, migrations, auth setup"
git push origin main
```

---

**Status**: Ready for handler implementation 🚀
