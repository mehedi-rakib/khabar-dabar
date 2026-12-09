package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained()
		table.String("month_year")
		table.Decimal("total_amount", 12, 2)
		table.Decimal("paid_amount", 12, 2).Default(0)
		table.Enum("status", "pending", "partial", "paid").Default("pending")
		table.Enum("payment_method", "cash", "transfer", "check", "pending").Default("pending")
		table.Timestamp("payment_date").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
		table.Unique("user_id", "month_year")
		table.Index("month_year")
		table.Index("status")
		table.Index("payment_date")
	})
}
