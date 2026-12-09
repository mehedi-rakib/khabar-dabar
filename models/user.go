package models

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64             `json:"id"`
	Name            string            `json:"name"`
	Email           string            `json:"email"`
	Phone           string            `json:"phone"`
	EmailVerifiedAt *time.Time        `json:"email_verified_at"`
	Password        string            `json:"-"`
	RememberToken   *string           `json:"-"`
	Role            string            `json:"role"`
	Permissions     json.RawMessage   `json:"permissions"`
	Active          bool              `json:"active"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func (u User) GetPermissions() []string {
	var perms []string
	if len(u.Permissions) > 0 {
		_ = json.Unmarshal(u.Permissions, &perms)
	}
	return perms
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

type LunchEntry struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	Date           time.Time  `json:"date"`
	LunchTaken     bool       `json:"lunch_taken"`
	LunchPrice     float64    `json:"lunch_price"`
	Cancelled      bool       `json:"cancelled"`
	CancelledReason string    `json:"cancelled_reason"`
	CancelledAt    *time.Time `json:"cancelled_at"`
	PaymentStatus  string     `json:"payment_status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Pricing struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Price         float64   `json:"price"`
	EffectiveDate time.Time `json:"effective_date"`
	Active        bool      `json:"active"`
	SetByAdminID  int64     `json:"set_by_admin_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Payment struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	MonthYear     string     `json:"month_year"`
	TotalAmount   float64    `json:"total_amount"`
	PaidAmount    float64    `json:"paid_amount"`
	Status        string     `json:"status"`
	PaymentMethod string     `json:"payment_method"`
	PaymentDate   *time.Time `json:"payment_date"`
	Notes         string     `json:"notes"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type WhatsAppMessage struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id"`
	PhoneNumber  string     `json:"phone_number"`
	MessageType  string     `json:"message_type"`
	Content      string     `json:"content"`
	Status       string     `json:"status"`
	RetryCount   int        `json:"retry_count"`
	RetryAt      *time.Time `json:"retry_at"`
	SentAt       *time.Time `json:"sent_at"`
	ErrorMessage string     `json:"error_message"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
