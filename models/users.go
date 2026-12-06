package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Users skips deactivated accounts when loading the logged-in user, so an employee
// the admin deactivates is logged out on their next request...
type Users struct {
	auth.ModelUsers[User]
}

func NewUsers() Users {
	return Users{auth.ModelUsers[User]{Username: "username"}}
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).Find(ctx, id)

	return auth.Found(&user, err)
}
