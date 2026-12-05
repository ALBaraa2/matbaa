package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrderAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Unique().Constrained().CascadeOnDelete()
		table.String("original_name")
		table.String("path")
		table.String("mime").Length(150)
		table.BigInteger("size")
		table.ForeignID("uploaded_by").References("users")
		table.Timestamps()
	})
}
