package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhatsappMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained()
		table.String("phone_number")
		table.Enum("message_type", "lunch_cancel", "payment_reminder", "other")
		table.Text("content")
		table.Enum("status", "queued", "sent", "failed").Default("queued")
		table.Integer("retry_count").Default(0)
		table.Timestamp("retry_at").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.String("error_message").Nullable()
		table.Timestamps()
		table.Index("status")
		table.Index("message_type")
		table.Index("created_at")
		table.Index("retry_at")
	})
}
