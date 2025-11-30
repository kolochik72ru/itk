package service

import (
	"context"
	"database/sql"
	"errors"

	"itk/internal/repository"

	"github.com/google/uuid"
)

var ErrInsufficient = errors.New("insufficient funds")

// ServiceAPI is the interface used by worker so tests can mock
type ServiceAPI interface {
	Operation(ctx context.Context, id uuid.UUID, op string, amount int64) error
	GetBalance(ctx context.Context, id uuid.UUID) (int64, error)
}

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// Operation performs deposit or withdraw in a transaction (uses repo.Tx)
func (s *Service) Operation(ctx context.Context, id uuid.UUID, op string, amount int64) error {
	// transaction ensures atomicity
	return s.repo.Tx(ctx, func(tx *sql.Tx) error {
		bal, err := s.repo.SelectForUpdate(tx, id)
		if err != nil {
			return err
		}

		switch op {
		case "DEPOSIT":
			bal += amount
		case "WITHDRAW":
			if bal < amount {
				return ErrInsufficient
			}
			bal -= amount
		default:
			return errors.New("unknown operation")
		}

		if err := s.repo.UpdateBalance(tx, id, bal); err != nil {
			return err
		}
		if err := s.repo.AddOp(tx, id, op, amount); err != nil {
			return err
		}
		return nil
	})
}

func (s *Service) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	return s.repo.GetBalance(ctx, id)
}
