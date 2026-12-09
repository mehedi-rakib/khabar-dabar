package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLunchEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "lunch_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained()
		table.Date("date")
		table.Boolean("lunch_taken").Default(true)
		table.Decimal("lunch_price", 10, 2)
		table.Boolean("cancelled").Default(false)
		table.String("cancelled_reason").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Enum("payment_status", "pending", "paid", "waived").Default("pending")
		table.Timestamps()
		table.Unique("user_id", "date")
		table.Index("date")
		table.Index("cancelled")
		table.Index("payment_status")
	})
}
