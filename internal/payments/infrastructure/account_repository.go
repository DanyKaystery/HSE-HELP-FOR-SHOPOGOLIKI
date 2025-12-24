package infrastructure

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepositoryPostgres struct {
	pool *pgxpool.Pool
}

func NewAccountRepositoryPostgres(pool *pgxpool.Pool) *AccountRepositoryPostgres {
	return &AccountRepositoryPostgres{pool: pool}
}

func (r *AccountRepositoryPostgres) CreateAccount(ctx context.Context, userID string) error {
	now := time.Now().UTC()
	_, err := r.pool.Exec(ctx, `
		INSERT INTO accounts (userid, balance, created_at, updated_at)
		VALUES ($1, 0, $2, $2)
		ON CONFLICT (userid) DO NOTHING
	`, userID, now)
	return err
}

func (r *AccountRepositoryPostgres) TopUp(ctx context.Context, userID string, amount int64) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	now := time.Now().UTC()

	_, err = tx.Exec(ctx, `
		INSERT INTO accounts (userid, balance, created_at, updated_at)
		VALUES ($1, 0, $2, $2)
		ON CONFLICT (userid) DO NOTHING
	`, userID, now)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE accounts
		SET balance = balance + $1,
		    updated_at = $2
		WHERE userid = $3
	`, amount, now, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AccountRepositoryPostgres) GetBalance(ctx context.Context, userID string) (int64, error) {
	var balance int64
	err := r.pool.QueryRow(ctx, `SELECT balance FROM accounts WHERE userid = $1`, userID).Scan(&balance)
	return balance, err
}
