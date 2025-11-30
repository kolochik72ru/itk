package internal_tests

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"itk/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestGetBalance_NoRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock error: %v", err)
	}
	defer db.Close()

	repo := repository.New(db)
	wid := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT balance FROM wallets WHERE id=$1")).
		WithArgs(wid).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetBalance(context.Background(), wid)
	if err == nil {
		t.Fatalf("expected error")
	}
}
