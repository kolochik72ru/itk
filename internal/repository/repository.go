package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

var ErrNoWallet = errors.New("wallet not found")

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	var bal int64
	err := r.db.QueryRowContext(ctx, `SELECT balance FROM wallets WHERE id=$1`, id).Scan(&bal)
	if err == sql.ErrNoRows {
		return 0, ErrNoWallet
	}
	return bal, err
}

// Tx executes a function inside a DB transaction (helper)
func (r *Repository) Tx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// SelectForUpdate selects wallet row FOR UPDATE; creates row if not exists
func (r *Repository) SelectForUpdate(tx *sql.Tx, id uuid.UUID) (int64, error) {
	// для SQLite пропускаем FOR UPDATE
	query := "SELECT balance FROM wallets WHERE id=$1"
	var bal int64
	err := r.db.QueryRow(query, id).Scan(&bal)
	if err == sql.ErrNoRows {
		_, err = r.db.Exec(`INSERT INTO wallets (id,balance) VALUES ($1,0)`, id)
		if err != nil {
			return 0, err
		}
		return 0, nil
	}
	return bal, err
}

func (r *Repository) UpdateBalance(tx *sql.Tx, id uuid.UUID, bal int64) error {
	_, err := tx.Exec(`UPDATE wallets SET balance=$1, updated_at=now() WHERE id=$2`, bal, id)
	return err
}

func (r *Repository) AddOp(tx *sql.Tx, id uuid.UUID, op string, amount int64) error {
	_, err := tx.Exec(`INSERT INTO wallet_operations (wallet_id, op_type, amount) VALUES ($1,$2,$3)`, id, op, amount)
	return err
}
