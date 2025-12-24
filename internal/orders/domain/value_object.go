package domain

import "errors"

type MoneyAmount int64

type OrderDescription string

var (
	ErrInvalidAmount      = errors.New("invalid amount")
	ErrEmptyDescription   = errors.New("empty description")
	ErrDescriptionTooLong = errors.New("description too long")
)

const maxDescriptionLength = 255

func NewMoneyAmount(value int64) (MoneyAmount, error) {
	if value <= 0 {
		return 0, ErrInvalidAmount
	}
	return MoneyAmount(value), nil
}

func (m MoneyAmount) Int64() int64 {
	return int64(m)
}

func NewOrderDescription(value string) (OrderDescription, error) {
	if len(value) == 0 {
		return "", ErrEmptyDescription
	}
	if len(value) > maxDescriptionLength {
		return "", ErrDescriptionTooLong
	}
	return OrderDescription(value), nil
}

func (d OrderDescription) String() string {
	return string(d)
}
