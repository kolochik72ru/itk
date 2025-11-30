package internal_tests

import (
	"context"
	"testing"
	"time"

	"itk/internal/worker"

	"github.com/google/uuid"
)

// fake service implementing service.ServiceAPI
type fakeSvc struct {
	bal int64
}

func (f *fakeSvc) Operation(ctx context.Context, id uuid.UUID, op string, amount int64) error {
	switch op {
	case "DEPOSIT":
		f.bal += amount
	case "WITHDRAW":
		f.bal -= amount
	default:
	}
	return nil
}

func (f *fakeSvc) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	return f.bal, nil
}

func TestWorkerSerializesPerWallet(t *testing.T) {
	f := &fakeSvc{}
	wm := worker.New(f, 10, 2*time.Second)
	defer wm.Close()

	id := uuid.New()
	r1 := make(chan error, 1)
	r2 := make(chan error, 1)

	wm.Enqueue(worker.Task{WalletID: id, Op: "DEPOSIT", Amount: 10, Resp: r1})
	wm.Enqueue(worker.Task{WalletID: id, Op: "DEPOSIT", Amount: 20, Resp: r2})

	select {
	case err := <-r1:
		if err != nil {
			t.Fatalf("r1 err: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting r1")
	}
	select {
	case err := <-r2:
		if err != nil {
			t.Fatalf("r2 err: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting r2")
	}

	if f.bal != 30 {
		t.Fatalf("expected balance 30, got %d", f.bal)
	}
}
