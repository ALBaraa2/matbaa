package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addPerformanceIndexes speeds up "latest activity" and the orders search. Searches
// match text anywhere in a value ("%النور%"), which ordinary indexes can't serve;
// pg_trgm's trigram indexes can. pg_trgm is a trusted extension, so the database
// owner may enable it without being a superuser...
func addPerformanceIndexes(ctx context.Context) error {
	err := schema.Alter(ctx, "order_events", func(table *schema.Blueprint) {
		table.Index("at")
	})
	if err != nil {
		return err
	}

	statements := []string{
		"create extension if not exists pg_trgm",
		"create index customers_name_trgm_index on customers using gin (name gin_trgm_ops)",
		"create index customers_phone_trgm_index on customers using gin (phone gin_trgm_ops)",
		"create index orders_number_trgm_index on orders using gin (number gin_trgm_ops)",
		"create index orders_description_trgm_index on orders using gin (description gin_trgm_ops)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
