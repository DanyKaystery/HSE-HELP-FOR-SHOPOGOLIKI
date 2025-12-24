package infrastructure

import "time"

type inboxRecord struct {
	ID          int64
	MessageID   string
	AggregateID string
	EventType   string
	Payload     []byte
	CreatedAt   time.Time
	ProcessedAt *time.Time
}
