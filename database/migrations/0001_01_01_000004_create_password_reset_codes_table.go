package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPasswordResetCodesTable(ctx context.Context) error {
	return schema.Create(ctx, "password_reset_codes", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Index()
		table.String("code_hash")
		table.Timestamp("expires_at")
		table.Integer("attempts").Default(0)
		table.Timestamp("created_at").UseCurrent()
	})
}
