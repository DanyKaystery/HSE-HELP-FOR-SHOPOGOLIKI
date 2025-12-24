package domain

import (
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/events"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
)

type PaymentProcessedEvent struct {
	events.BaseEvent

	PaymentID   models.PaymentID
	OrderID     models.OrderID
	UserID      models.UserID
	Amount      MoneyAmount
	Description PaymentDescription
	Status      string
}

func NewPaymentProcessedEvent(
	paymentID models.PaymentID,
	orderID models.OrderID,
	userID models.UserID,
	amount MoneyAmount,
	description PaymentDescription,
	status string,
	occurredAt time.Time,
) PaymentProcessedEvent {
	return PaymentProcessedEvent{
		BaseEvent: events.BaseEvent{
			EventTypeValue:   events.EventTypePaymentProcessed,
			AggregateIDValue: orderID.String(),
			OccurredAtValue:  occurredAt,
		},
		PaymentID:   paymentID,
		OrderID:     orderID,
		UserID:      userID,
		Amount:      amount,
		Description: description,
		Status:      status,
	}
}
