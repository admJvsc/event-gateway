package ingest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/admJvsc/event-gateway/internal/domain"
	"github.com/admJvsc/event-gateway/internal/ports"
)

type fakeStore struct {
	seen     map[string]bool
	released []string
	err      error
}

func (f *fakeStore) Reserve(_ context.Context, key string, _ time.Duration) (ports.ReserveResult, error) {
	if f.err != nil {
		return 0, f.err
	}
	if f.seen[key] {
		return ports.ReserveDuplicate, nil
	}
	f.seen[key] = true
	return ports.ReserveAcquired, nil
}

func (f *fakeStore) MarkCompleted(_ context.Context, _ string) error { return nil }

func (f *fakeStore) Release(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.released = append(f.released, key)
	delete(f.seen, key)
	return nil
}

type fakePublisher struct {
	published []domain.Event
	err       error
}

func (f *fakePublisher) Publish(_ context.Context, event domain.Event) error {
	if f.err != nil {
		return f.err
	}
	f.published = append(f.published, event)
	return nil
}

func TestIngest_IdempotencyAndPublishFailure(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{seen: map[string]bool{}}
	pub := &fakePublisher{}
	svc := NewService(store, pub, time.Hour)

	evt := domain.Event{Source: "github", EventID: "deliv-1", Payload: []byte(`{}`)}

	status, err := svc.Ingest(ctx, evt)
	if err != nil || status != StatusAccepted {
		t.Fatalf("first ingest: got (%s, %v), want (accepted, nil)", status, err)
	}

	status, err = svc.Ingest(ctx, evt)
	if err != nil || status != StatusDuplicate {
		t.Fatalf("second ingest: got (%s, %v), want (duplicate, nil)", status, err)
	}
	if len(pub.published) != 1 {
		t.Fatalf("expected 1 published event, got %d", len(pub.published))
	}

	// Błąd kolejki powinien zwolnić klucz idempotencji.
	pub.err = errors.New("sqs down")
	evtRetry := domain.Event{Source: "github", EventID: "deliv-2", Payload: []byte(`{}`)}
	if _, err := svc.Ingest(ctx, evtRetry); err == nil {
		t.Fatal("expected publish error")
	}
	if len(store.released) != 1 || store.released[0] != "github:deliv-2" {
		t.Fatalf("expected released key github:deliv-2, got %v", store.released)
	}
}
