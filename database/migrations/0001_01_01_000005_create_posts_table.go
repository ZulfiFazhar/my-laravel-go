package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.String("slug").Unique()
		table.Text("excerpt").Nullable()
		table.Text("content")
		table.String("status").Default("draft")
		table.String("meta_title").Nullable()
		table.Text("meta_description").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("status", "published_at")
	})
}
