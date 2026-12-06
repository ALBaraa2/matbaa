package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Role string

const (
	Receptionist Role = "receptionist"
	Operator     Role = "operator"
	Delivery     Role = "delivery"
	Admin        Role = "admin"
)

// Home names the route of the role's own dashboard.
func (r Role) Home() string {
	switch r {
	case Receptionist:
		return "reception"
	case Operator:
		return "printing"
	case Delivery:
		return "delivery"
	default:
		return "admin"
	}
}

type User struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Username      string     `json:"username"`
	Password      string     `json:"-"`
	Role          Role       `json:"role"`
	IsActive      bool       `json:"is_active"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	RememberToken *string    `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// CanViewAccount reports whether the user may see account status and payment details,
// which belong to delivery and administration only...
func (u *User) CanViewAccount() bool {
	return u.Role == Delivery || u.Role == Admin
}
