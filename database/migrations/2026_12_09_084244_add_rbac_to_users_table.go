package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRbacToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("phone").After("email")
		table.Enum("role", "admin", "manager", "staff").Default("staff").After("phone")
		table.JSON("permissions").Nullable().After("role")
		table.Boolean("active").Default(true).After("permissions")
	})
}
