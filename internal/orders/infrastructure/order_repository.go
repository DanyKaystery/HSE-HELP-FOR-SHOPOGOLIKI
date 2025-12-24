package infrastructure

import (
	"context"
	"encoding/json"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/orders/domain"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/events"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
	"github.com/jackc/pgx/v5"
)

type OrderRepositoryPostgres struct {
	conn *pgx.Conn
}

func NewOrderRepositoryPostgres(conn *pgx.Conn) *OrderRepositoryPostgres {
	return &OrderRepositoryPostgres{conn: conn}
}

func (r *OrderRepositoryPostgres) Save(ctx context.Context, order *domain.Order) error {
	tx, err := r.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
INSERT INTO orders (id, userid, amount, description, status, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT (id) DO UPDATE SET
	userid = EXCLUDED.userid,
	amount = EXCLUDED.amount,
	description = EXCLUDED.description,
	status = EXCLUDED.status,
	updated_at = EXCLUDED.updated_at
`,
		order.ID().String(),
		order.UserID().String(),
		order.Amount().Int64(),
		order.Description().String(),
		order.Status().String(),
		order.CreatedAt(),
		order.UpdatedAt(),
	)
	if err != nil {
		return err
	}

	for _, e := range order.Events() {
		if err := r.insertOutboxRecord(ctx, tx, e); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	order.ClearEvents()
	return nil
}

func (r *OrderRepositoryPostgres) insertOutboxRecord(ctx context.Context, tx pgx.Tx, e events.DomainEvent) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
INSERT INTO order_outbox (aggregate_id, event_type, payload, created_at)
VALUES ($1,$2,$3,$4)
`, e.AggregateID(), string(e.EventType()), payload, time.Now().UTC())
	return err
}

func (r *OrderRepositoryPostgres) FindByID(ctx context.Context, id models.OrderID) (*domain.Order, error) {
	row := r.conn.QueryRow(ctx, `
SELECT id, userid, amount, description, status, created_at, updated_at
FROM orders
WHERE id = $1
`, id.String())

	var (
		orderIDStr     string
		userIDStr      string
		amountValue    int64
		descriptionStr string
		statusStr      string
		createdAt      time.Time
		updatedAt      time.Time
	)

	if err := row.Scan(&orderIDStr, &userIDStr, &amountValue, &descriptionStr, &statusStr, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	amount, err := domain.NewMoneyAmount(amountValue)
	if err != nil {
		return nil, err
	}
	desc, err := domain.NewOrderDescription(descriptionStr)
	if err != nil {
		return nil, err
	}

	o, err := domain.NewOrder(models.NewUserID(userIDStr), amount, desc)
	if err != nil {
		return nil, err
	}
	o.ClearEvents()
	o.OverrideID(models.NewOrderID(orderIDStr))
	o.OverrideStatus(models.Status(statusStr))
	o.OverrideTimestamps(createdAt, updatedAt)

	return o, nil
}

func (r *OrderRepositoryPostgres) FindByUserID(ctx context.Context, userID models.UserID) ([]*domain.Order, error) {
	rows, err := r.conn.Query(ctx, `
SELECT id, userid, amount, description, status, created_at, updated_at
FROM orders
WHERE userid = $1
ORDER BY created_at DESC
`, userID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*domain.Order
	for rows.Next() {
		var (
			orderIDStr     string
			userIDStr      string
			amountValue    int64
			descriptionStr string
			statusStr      string
			createdAt      time.Time
			updatedAt      time.Time
		)

		if err := rows.Scan(&orderIDStr, &userIDStr, &amountValue, &descriptionStr, &statusStr, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		amount, err := domain.NewMoneyAmount(amountValue)
		if err != nil {
			return nil, err
		}
		desc, err := domain.NewOrderDescription(descriptionStr)
		if err != nil {
			return nil, err
		}

		o, err := domain.NewOrder(models.NewUserID(userIDStr), amount, desc)
		if err != nil {
			return nil, err
		}
		o.ClearEvents()
		o.OverrideID(models.NewOrderID(orderIDStr))
		o.OverrideStatus(models.Status(statusStr))
		o.OverrideTimestamps(createdAt, updatedAt)

		result = append(result, o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
