package domain

import (
	"context"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
)

type OrderRepository interface {
	Save(ctx context.Context, order *Order) error
	FindByID(ctx context.Context, id models.OrderID) (*Order, error)
	FindByUserID(ctx context.Context, userID models.UserID) ([]*Order, error)
}
