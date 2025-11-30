package internal_tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"itk/internal/httpapi"
	"itk/internal/worker"

	"github.com/google/uuid"
)

// fakeService реализует интерфейс ServiceAPI для тестов
type fakeService struct{}

func (f *fakeService) Operation(ctx context.Context, id uuid.UUID, op string, amount int64) error {
	return nil
}

func (f *fakeService) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	return 777, nil
}

func TestPostBadJSON(t *testing.T) {
	svc := &fakeService{}
	wm := worker.New(svc, 10, 2*1e9)
	defer wm.Close()

	router := httpapi.NewRouter(svc, wm)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader([]byte("{bad")))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestGetWallet(t *testing.T) {
	svc := &fakeService{}
	wm := worker.New(svc, 10, 2*1e9)
	defer wm.Close()

	router := httpapi.NewRouter(svc, wm)

	wid := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+wid.String(), nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	balance, ok := body["balance"].(float64)
	if !ok {
		t.Fatalf("expected numeric balance, got %v", body["balance"])
	}

	if balance != 777 {
		t.Fatalf("expected balance 777, got %v", balance)
	}
}
