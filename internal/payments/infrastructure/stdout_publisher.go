package infrastructure

import (
	"context"
	"fmt"
)

type StdoutPublisher struct {
}

func NewStdoutPublisher() *StdoutPublisher {
	return &StdoutPublisher{}
}

func (p *StdoutPublisher) Publish(ctx context.Context, eventType string, aggregateID string, payload []byte) error {
	fmt.Printf("PAYMENTS OUTBOX PUBLISH type=%s aggregate_id=%s payload=%s\n", eventType, aggregateID, string(payload))
	return nil
}
