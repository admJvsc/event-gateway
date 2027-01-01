package domain

import "time"

type Event struct {
	Source      string
	EventID     string
	RequestID   string
	Payload     []byte
	ReceivedAt  time.Time
}

func (e Event) IdempotencyKey() string {
	return e.Source + ":" + e.EventID
}