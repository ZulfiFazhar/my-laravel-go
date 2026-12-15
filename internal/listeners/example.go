package listeners

import (
	"context"
	"log/slog"

	"laravel-go/internal/events"
)

func HandleExample(ctx context.Context, e events.ExampleEvent) error {
	slog.InfoContext(ctx, "Example event received", "id", e.ID)

	return nil
}
