package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPricingTable(ctx context.Context) error {
	return schema.Create(ctx, "pricing", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Decimal("price", 10, 2)
		table.Date("effective_date")
		table.Boolean("active").Default(true)
		table.BigInteger("set_by_admin_id")
		table.Timestamps()
		table.Index("name")
		table.Index("effective_date")
		table.Index("active")
	})
}
