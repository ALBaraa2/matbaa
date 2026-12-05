package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("username").Length(50).Unique()
		table.String("password")
		table.Enum("role", "receptionist", "operator", "delivery", "admin")
		table.Boolean("is_active").Default(true)
		table.Timestamp("last_login_at").Nullable()
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
