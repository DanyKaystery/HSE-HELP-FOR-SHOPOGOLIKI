package domain

import (
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/events"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
)

const (
	EventTypeOrderCreated events.EventType = "order.created"
)

type OrderCreatedEvent struct {
	events.BaseEvent

	OrderID     models.OrderID
	UserID      models.UserID
	Amount      MoneyAmount
	Description OrderDescription
}

func NewOrderCreatedEvent(
	orderID models.OrderID,
	userID models.UserID,
	amount MoneyAmount,
	description OrderDescription,
	occurredAt time.Time,
) OrderCreatedEvent {
	return OrderCreatedEvent{
		BaseEvent: events.BaseEvent{
			EventTypeValue:   EventTypeOrderCreated,
			AggregateIDValue: orderID.String(),
			OccurredAtValue:  occurredAt,
		},
		OrderID:     orderID,
		UserID:      userID,
		Amount:      amount,
		Description: description,
	}
}
