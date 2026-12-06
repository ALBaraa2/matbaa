package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addOrdersCustomerIndex serves a customer's orders, including the orders search,
// which matches customers by name or phone first and then their orders by id...
func addOrdersCustomerIndex(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Index("customer_id")
	})
}
