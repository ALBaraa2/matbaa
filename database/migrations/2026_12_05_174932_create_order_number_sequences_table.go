package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// One row per year, locked while an order takes the next number...
func createOrderNumberSequencesTable(ctx context.Context) error {
	return schema.Create(ctx, "order_number_sequences", func(table *schema.Blueprint) {
		table.Integer("year").Primary()
		table.Integer("last_number").Default(0)
	})
}
