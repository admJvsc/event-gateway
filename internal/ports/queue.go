package ports

import (
	"context"

	"github.com/admJvsc/event-gateway/internal/domain"
)

type EventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}
