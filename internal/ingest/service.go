package ingest

import (
	"context"
	"fmt"
	"time"

	"github.com/admJvsc/event-gateway/internal/domain"
	"github.com/admJvsc/event-gateway/internal/ports"
)

type Status string

const (
	StatusAccepted  Status = "accepted"
	StatusDuplicate Status = "duplicate"
)

type Service struct {
	store     ports.IdempotencyStore
	publisher ports.EventPublisher
	ttl       time.Duration
}

func NewService(store ports.IdempotencyStore, publisher ports.EventPublisher, ttl time.Duration) *Service {
	return &Service{
		store:     store,
		publisher: publisher,
		ttl:       ttl,
	}
}

func (s *Service) Ingest(ctx context.Context, event domain.Event) (Status, error) {
	key := event.IdempotencyKey()

	res, err := s.store.Reserve(ctx, key, s.ttl)
	if err != nil {
		return "", fmt.Errorf("reserve idempotency key: %w", err)
	}
	if res == ports.ReserveDuplicate {
		return StatusDuplicate, nil
	}

	if err := s.publisher.Publish(ctx, event); err != nil {
		_ = s.store.Release(ctx, key)
		return "", fmt.Errorf("publish event: %w", err)
	}

	_ = s.store.MarkCompleted(ctx, key)
	return StatusAccepted, nil
}
