package migrations

import (
	"context"

	"go.laravel.com/schema"
)

var paymentMethods = []string{"bank", "palpay", "jawwal", "cash"}

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Length(20).Unique()
		table.ForeignID("customer_id").Constrained()
		table.String("description").Length(500)
		table.Enum("priority", "normal", "urgent").Default("normal")
		table.Enum("print_location", "internal", "external").Default("internal")
		table.Enum("print_type", "bw", "color", "binding", "other")
		table.String("paper_type").Length(100)
		table.Integer("pages")
		table.Integer("copies")
		table.Text("specs").Default("")
		table.Text("notes").Default("")
		table.Enum("status", "pending", "in_progress", "external_waiting", "external_arrived", "ready", "delivered", "cancelled")

		table.ForeignID("created_by").References("users")
		table.ForeignID("operator_id").Nullable().References("users")
		table.Timestamp("started_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamp("external_arrived_at").Nullable()
		table.ForeignID("external_arrived_by").Nullable().References("users")
		table.Timestamp("received_for_delivery_at").Nullable()
		table.ForeignID("received_for_delivery_by").Nullable().References("users")
		table.Timestamp("delivered_at").Nullable()
		table.ForeignID("delivered_by").Nullable().References("users")

		table.Enum("account_status", "paid", "on_account").Nullable()
		table.Enum("payment_method", paymentMethods...).Nullable()
		table.Timestamp("settled_at").Nullable()
		table.ForeignID("settled_by").Nullable().References("users")
		table.Enum("settlement_method", paymentMethods...).Nullable()

		table.Timestamp("cancelled_at").Nullable()
		table.ForeignID("cancelled_by").Nullable().References("users")
		table.Timestamps()

		table.Check("orders_pages_check", "pages >= 1")
		table.Check("orders_copies_check", "copies >= 1")
		table.Index("status", "priority", "created_at")
		table.Index("print_location")
		table.Index("created_at")
		table.Index("operator_id")
		table.Index("received_for_delivery_by")
	})
}
