package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"itk/internal/service"
	"itk/internal/worker"
)

type API struct {
	svc service.ServiceAPI
	wm  *worker.Manager
}

func NewRouter(svc service.ServiceAPI, wm *worker.Manager) http.Handler {
	api := &API{svc: svc, wm: wm}
	r := chi.NewRouter()
	r.Post("/api/v1/wallet", api.postWallet)
	r.Get("/api/v1/wallets/{walletId}", api.getWallet)
	return r
}

type walletRequest struct {
	WalletId      uuid.UUID `json:"valletId"` // spec had typo valletId — kept to match TЗ
	OperationType string    `json:"operationType"`
	Amount        int64     `json:"amount"`
}

func (a *API) postWallet(w http.ResponseWriter, r *http.Request) {
	log.Printf("Incoming request: %s %s", r.Method, r.URL.Path)

	var req walletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to decode request: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	log.Printf("Parsed request: %+v", req)
	if req.Amount <= 0 {
		http.Error(w, "amount must be > 0", http.StatusBadRequest)
		return
	}
	if req.OperationType != "DEPOSIT" && req.OperationType != "WITHDRAW" {
		http.Error(w, "invalid operationType", http.StatusBadRequest)
		return
	}

	respCh := make(chan error, 1)
	task := worker.Task{
		WalletID: req.WalletId,
		Op:       req.OperationType,
		Amount:   req.Amount,
		Resp:     respCh,
	}
	a.wm.Enqueue(task)

	// wait for result with timeout (avoid forever-block)
	select {
	case err := <-respCh:
		log.Printf("Wallet %s operation %s %d result: %v", req.WalletId, req.OperationType, req.Amount, err)
		if err != nil {
			if err == service.ErrInsufficient {
				http.Error(w, "insufficient funds", http.StatusConflict)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
		return
	case <-time.After(15 * time.Second):
		http.Error(w, "timeout", http.StatusGatewayTimeout)
		return
	}
}

func (a *API) getWallet(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "walletId")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "bad wallet id", http.StatusBadRequest)
		return
	}
	bal, err := a.svc.GetBalance(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"walletId": id,
		"balance":  bal,
	})
}
