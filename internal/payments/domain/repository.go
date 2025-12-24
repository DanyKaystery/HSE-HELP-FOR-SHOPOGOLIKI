package domain

import (
	"context"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
)

type PaymentRepository interface {
	Save(ctx context.Context, payment *Payment) error
	FindByID(ctx context.Context, id models.PaymentID) (*Payment, error)
	FindByUserID(ctx context.Context, userID models.UserID) ([]*Payment, error)
}
