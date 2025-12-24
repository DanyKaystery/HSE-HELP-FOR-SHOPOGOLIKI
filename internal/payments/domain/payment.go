package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/events"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
)

var (
	ErrInvalidUserID       = errors.New("invalid user id")
	ErrInvalidOrderID      = errors.New("invalid order id")
	ErrInvalidStatusChange = errors.New("invalid status change")
)

type Payment struct {
	id          models.PaymentID
	orderID     models.OrderID
	userID      models.UserID
	amount      MoneyAmount
	description PaymentDescription
	status      models.Status
	createdAt   time.Time
	updatedAt   time.Time
	events      []events.DomainEvent
}

func NewPaymentID() models.PaymentID {
	return models.NewPaymentID(uuid.NewString())
}

func NewPayment(orderID models.OrderID, userID models.UserID, amount MoneyAmount, description PaymentDescription) (*Payment, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
	}
	if orderID == "" {
		return nil, ErrInvalidOrderID
	}

	now := time.Now().UTC()

	p := &Payment{
		id:          NewPaymentID(),
		orderID:     orderID,
		userID:      userID,
		amount:      amount,
		description: description,
		status:      models.StatusNew,
		createdAt:   now,
		updatedAt:   now,
	}

	return p, nil
}

func (p *Payment) ID() models.PaymentID {
	return p.id
}

func (p *Payment) OrderID() models.OrderID {
	return p.orderID
}

func (p *Payment) UserID() models.UserID {
	return p.userID
}

func (p *Payment) Amount() MoneyAmount {
	return p.amount
}

func (p *Payment) Description() PaymentDescription {
	return p.description
}

func (p *Payment) Status() models.Status {
	return p.status
}

func (p *Payment) CreatedAt() time.Time {
	return p.createdAt
}

func (p *Payment) UpdatedAt() time.Time {
	return p.updatedAt
}

func (p *Payment) Events() []events.DomainEvent {
	copied := make([]events.DomainEvent, len(p.events))
	copy(copied, p.events)
	return copied
}

func (p *Payment) ClearEvents() {
	p.events = nil
}

func (p *Payment) StartProcessing() error {
	if p.status != models.StatusNew {
		return ErrInvalidStatusChange
	}

	p.status = models.StatusProcessing
	p.updatedAt = time.Now().UTC()

	return nil
}

func (p *Payment) Finish() error {
	if p.status != models.StatusProcessing {
		return ErrInvalidStatusChange
	}

	p.status = models.StatusFinished
	p.events = append(p.events, NewPaymentProcessedEvent(
		p.id,
		p.orderID,
		p.userID,
		p.amount,
		p.description,
		"FINISHED",
		time.Now().UTC(),
	))

	return nil
}

func (p *Payment) Cancel() error {
	if p.status != models.StatusNew && p.status != models.StatusProcessing {
		return ErrInvalidStatusChange
	}

	p.status = models.StatusCancelled
	p.events = append(p.events, NewPaymentProcessedEvent(
		p.id,
		p.orderID,
		p.userID,
		p.amount,
		p.description,
		"CANCELLED",
		time.Now().UTC(),
	))

	p.updatedAt = time.Now().UTC()

	return nil
}
