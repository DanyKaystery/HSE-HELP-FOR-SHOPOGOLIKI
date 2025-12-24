package domain

import (
	"errors"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/events"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
	"github.com/google/uuid"
)

var (
	ErrInvalidUserID       = errors.New("invalid user id")
	ErrInvalidStatusChange = errors.New("invalid status change")
)

type Order struct {
	id          models.OrderID
	userID      models.UserID
	amount      MoneyAmount
	description OrderDescription
	status      models.Status
	createdAt   time.Time
	updatedAt   time.Time
	events      []events.DomainEvent
}

func NewOrderID() models.OrderID {
	return models.NewOrderID(uuid.NewString())
}

func NewOrder(userID models.UserID, amount MoneyAmount, description OrderDescription) (*Order, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
	}

	now := time.Now().UTC()
	order := &Order{
		id:          NewOrderID(),
		userID:      userID,
		amount:      amount,
		description: description,
		status:      models.StatusNew,
		createdAt:   now,
		updatedAt:   now,
	}

	order.raiseOrderCreatedEvent()
	return order, nil
}

func (o *Order) ID() models.OrderID             { return o.id }
func (o *Order) UserID() models.UserID          { return o.userID }
func (o *Order) Amount() MoneyAmount            { return o.amount }
func (o *Order) Description() OrderDescription  { return o.description }
func (o *Order) Status() models.Status          { return o.status }
func (o *Order) CreatedAt() time.Time           { return o.createdAt }
func (o *Order) UpdatedAt() time.Time           { return o.updatedAt }
func (o *Order) Events() []events.DomainEvent   { copied := make([]events.DomainEvent, len(o.events)); copy(copied, o.events); return copied }
func (o *Order) ClearEvents()                   { o.events = nil }

func (o *Order) StartProcessing() error {
	if o.status != models.StatusNew {
		return ErrInvalidStatusChange
	}
	o.status = models.StatusProcessing
	o.updatedAt = time.Now().UTC()
	return nil
}

func (o *Order) Finish() error {
	if o.status != models.StatusProcessing {
		return ErrInvalidStatusChange
	}
	o.status = models.StatusFinished
	o.updatedAt = time.Now().UTC()
	return nil
}

func (o *Order) Cancel() error {
	if o.status != models.StatusNew && o.status != models.StatusProcessing {
		return ErrInvalidStatusChange
	}
	o.status = models.StatusCancelled
	o.updatedAt = time.Now().UTC()
	return nil
}

func (o *Order) raiseOrderCreatedEvent() {
	e := NewOrderCreatedEvent(o.id, o.userID, o.amount, o.description, o.createdAt)
	o.events = append(o.events, e)
}

func (o *Order) OverrideID(id models.OrderID) {
	o.id = id
}

func (o *Order) OverrideStatus(status models.Status) {
	o.status = status
}

func (o *Order) OverrideTimestamps(createdAt, updatedAt time.Time) {
	o.createdAt = createdAt
	o.updatedAt = updatedAt
}
