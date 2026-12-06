package services

import (
	"context"
	"time"
	_ "time/tzdata"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// AdminPassword is the first administrator's password, used once by the admin seeder...
	AdminPassword string
	// Timezone is the shop's local time, used for the year in order numbers and for "today"...
	Timezone *time.Location
}

func New(env *config.Env, app *laravel.App) Services {
	timezone, err := time.LoadLocation(env.String("APP_TIMEZONE", "Asia/Gaza"))
	if err != nil {
		timezone = time.UTC
	}

	return Services{
		AdminPassword: env.String("ADMIN_PASSWORD", ""),
		Timezone:      timezone,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
