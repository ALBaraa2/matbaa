package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// AdminPassword is the first administrator's password, used once by the admin seeder...
	AdminPassword string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AdminPassword: env.String("ADMIN_PASSWORD", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
