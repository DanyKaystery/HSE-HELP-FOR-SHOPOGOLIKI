package events

import "time"

type EventType string

type DomainEvent interface {
	EventType() EventType
	AggregateID() string
	OccurredAt() time.Time
}

type BaseEvent struct {
	EventTypeValue   EventType
	AggregateIDValue string
	OccurredAtValue  time.Time
}

func (e BaseEvent) EventType() EventType {
	return e.EventTypeValue
}

func (e BaseEvent) AggregateID() string {
	return e.AggregateIDValue
}

func (e BaseEvent) OccurredAt() time.Time {
	return e.OccurredAtValue
}
