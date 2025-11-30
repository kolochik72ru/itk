package worker

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"itk/internal/service"

	"github.com/google/uuid"
)

type Task struct {
	WalletID uuid.UUID
	Op       string
	Amount   int64
	Resp     chan error
}

type workerEntry struct {
	ch       chan Task
	lastSeen time.Time
}

type Manager struct {
	svc     service.ServiceAPI
	bufSize int
	idleTTL time.Duration
	mu      sync.RWMutex
	workers map[uuid.UUID]*workerEntry
	stopGC  chan struct{}
	db      *sql.DB
}

func New(svc service.ServiceAPI, bufSize int, idleTTL time.Duration) *Manager {
	m := &Manager{
		svc:     svc,
		bufSize: bufSize,
		idleTTL: idleTTL,
		workers: make(map[uuid.UUID]*workerEntry),
		stopGC:  make(chan struct{}),
	}
	go m.gcLoop()
	return m
}

func (m *Manager) Enqueue(task Task) {
	m.mu.Lock()
	we, ok := m.workers[task.WalletID]
	if !ok {
		ch := make(chan Task, m.bufSize)
		we = &workerEntry{ch: ch, lastSeen: time.Now()}
		m.workers[task.WalletID] = we
		go m.workerLoop(task.WalletID, ch)
	}
	we.lastSeen = time.Now()
	m.mu.Unlock()

	select {
	case we.ch <- task:
	default:
		we.ch <- task
	}
}

func (m *Manager) workerLoop(walletID uuid.UUID, ch chan Task) {
	for t := range ch {
		err := m.svc.Operation(context.Background(), walletID, t.Op, t.Amount)
		select {
		case t.Resp <- err:
		default:
		}
	}
}

func (m *Manager) gcLoop() {
	ticker := time.NewTicker(m.idleTTL / 2)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			cut := time.Now().Add(-m.idleTTL)
			m.mu.Lock()
			for id, we := range m.workers {
				if we.lastSeen.Before(cut) {
					close(we.ch)
					delete(m.workers, id)
					log.Printf("worker gc: stopped worker for %s", id.String())
				}
			}
			m.mu.Unlock()
		case <-m.stopGC:
			return
		}
	}
}

func (m *Manager) Close() {
	close(m.stopGC)
	m.mu.Lock()
	for _, we := range m.workers {
		close(we.ch)
	}
	m.workers = nil
	m.mu.Unlock()
}
