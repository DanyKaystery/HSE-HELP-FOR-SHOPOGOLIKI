package infrastructure

import (
	"context"
	"encoding/json"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/payments/domain"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/events"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
	"github.com/jackc/pgx/v5"
)

type PaymentRepositoryPostgres struct {
	db  DB
	hub *WebSocketHub
}

func NewPaymentRepositoryPostgres(db DB) *PaymentRepositoryPostgres {
	return &PaymentRepositoryPostgres{db: db, hub: nil}
}

func NewPaymentRepositoryPostgresWithHub(db DB, hub *WebSocketHub) *PaymentRepositoryPostgres {
	return &PaymentRepositoryPostgres{db: db, hub: hub}
}

func (r *PaymentRepositoryPostgres) Save(ctx context.Context, payment *domain.Payment) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := r.SaveTx(ctx, tx, payment); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	evs := payment.Events()
	payment.ClearEvents()

	if r.hub != nil {
		for _, e := range evs {
			processed, ok := e.(domain.PaymentProcessedEvent)
			if !ok {
				continue
			}
			msg, err := json.Marshal(map[string]any{
				"type":        "payment.processed",
				"paymentId":   processed.PaymentID.String(),
				"userId":      processed.UserID.String(),
				"amount":      processed.Amount.Int64(),
				"description": processed.Description.String(),
				"occurredAt":  processed.OccurredAt(),
			})
			if err == nil {
				r.hub.Broadcast(msg)
			}
		}
	}

	return nil
}

func (r *PaymentRepositoryPostgres) SaveTx(ctx context.Context, tx pgx.Tx, payment *domain.Payment) error {
	_, err := tx.Exec(ctx, `
INSERT INTO payments (id, orderid, userid, amount, description, status, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (id) DO UPDATE SET
  orderid = EXCLUDED.orderid,
  userid = EXCLUDED.userid,
  amount = EXCLUDED.amount,
  description = EXCLUDED.description,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at
`,
		payment.ID().String(),
		payment.OrderID().String(),
		payment.UserID().String(),
		payment.Amount().Int64(),
		payment.Description().String(),
		payment.Status().String(),
		payment.CreatedAt(),
		payment.UpdatedAt(),
	)
	if err != nil {
		return err
	}

	for _, e := range payment.Events() {
		if err := r.insertOutboxRecord(ctx, tx, e); err != nil {
			return err
		}
	}

	return nil
}

func (r *PaymentRepositoryPostgres) insertOutboxRecord(ctx context.Context, tx pgx.Tx, e events.DomainEvent) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
INSERT INTO payment_outbox (aggregate_id, event_type, payload, created_at)
VALUES ($1,$2,$3,$4)
`, e.AggregateID(), string(e.EventType()), payload, time.Now().UTC())
	return err
}

func (r *PaymentRepositoryPostgres) FindByID(ctx context.Context, id models.PaymentID) (*domain.Payment, error) {
	row := r.db.QueryRow(ctx, `
SELECT id, orderid, userid, amount, description, status, created_at, updated_at
FROM payments
WHERE id = $1
`, id.String())

	var (
		paymentID        string
		orderID          string
		userID           string
		amountValue      int64
		descriptionValue string
		statusValue      string
		createdAt        time.Time
		updatedAt        time.Time
	)

	if err := row.Scan(&paymentID, &orderID, &userID, &amountValue, &descriptionValue, &statusValue, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	amount, err := domain.NewMoneyAmount(amountValue)
	if err != nil {
		return nil, err
	}
	desc, err := domain.NewPaymentDescription(descriptionValue)
	if err != nil {
		return nil, err
	}

	p, err := domain.NewPayment(models.NewOrderID(orderID), models.NewUserID(userID), amount, desc)
	if err != nil {
		return nil, err
	}

	_ = paymentID
	_ = statusValue
	_ = createdAt
	_ = updatedAt

	return p, nil
}

func (r *PaymentRepositoryPostgres) FindByUserID(ctx context.Context, userID models.UserID) ([]*domain.Payment, error) {
	rows, err := r.db.Query(ctx, `
SELECT id, orderid, userid, amount, description, status, created_at, updated_at
FROM payments
WHERE userid = $1
`, userID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*domain.Payment

	for rows.Next() {
		var (
			paymentID        string
			orderID          string
			userIDValue      string
			amountValue      int64
			descriptionValue string
			statusValue      string
			createdAt        time.Time
			updatedAt        time.Time
		)

		if err := rows.Scan(&paymentID, &orderID, &userIDValue, &amountValue, &descriptionValue, &statusValue, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		amount, err := domain.NewMoneyAmount(amountValue)
		if err != nil {
			return nil, err
		}
		desc, err := domain.NewPaymentDescription(descriptionValue)
		if err != nil {
			return nil, err
		}

		p, err := domain.NewPayment(models.NewOrderID(orderID), models.NewUserID(userIDValue), amount, desc)
		if err != nil {
			return nil, err
		}

		_ = paymentID
		_ = statusValue
		_ = createdAt
		_ = updatedAt

		result = append(result, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
