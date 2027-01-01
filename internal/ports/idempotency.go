package ports

import (
	"context"
	"time"
)

type ReserveResult int

const (
	ReserveAcquired ReserveResult = iota
	ReserveDuplicate
)

type IdempotencyStore interface {
	// Reserve próbuje atomowo zarezerować klucz idempotencyjny na określony czas (ttl). Zwraca ReserveAcquired jeśli rezerwacja się powiodła, lub ReserveDuplicate jeśli klucz już istnieje.
	Reserve(ctx context.Context, key string, ttl time.Duration) (ReserveResult, error)
	// MarkCompleted oznacza klucz jako przetworzony (opcjonalne dla prostszych backendów).
	MarkCompleted(ctx context.Context, key string) error
	// Release zwalnia rezerwację w razie błędu publikacji do kolejki.
	Release(ctx context.Context, key string) error
}
