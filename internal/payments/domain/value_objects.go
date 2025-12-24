package domain

import "errors"

type MoneyAmount int64

type PaymentDescription string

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

func NewPaymentDescription(value string) (PaymentDescription, error) {
	if len(value) == 0 {
		return "", ErrEmptyDescription
	}
	if len(value) > maxDescriptionLength {
		return "", ErrDescriptionTooLong
	}
	return PaymentDescription(value), nil
}

func (d PaymentDescription) String() string {
	return string(d)
}
