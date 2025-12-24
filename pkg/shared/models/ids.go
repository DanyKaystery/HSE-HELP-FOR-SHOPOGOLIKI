package models

type OrderID string
type PaymentID string
type UserID string

func NewOrderID(value string) OrderID {
	return OrderID(value)
}

func NewPaymentID(value string) PaymentID {
	return PaymentID(value)
}

func NewUserID(value string) UserID {
	return UserID(value)
}

func (id OrderID) String() string {
	return string(id)
}

func (id PaymentID) String() string {
	return string(id)
}

func (id UserID) String() string {
	return string(id)
}
