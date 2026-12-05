package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrderEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.Enum("type",
			"created", "started", "completed", "received_for_delivery", "external_arrived", "external_received",
			"external_ready", "delivered", "account_recorded", "account_settled", "cancelled",
		)
		table.ForeignID("user_id").References("users")
		table.Timestamp("at")
		table.JSONB("details").Nullable()

		table.Index("order_id", "at")
	})
}
