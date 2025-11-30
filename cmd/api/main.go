package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"itk/internal/config"
	"itk/internal/httpapi"
	"itk/internal/migrations"
	"itk/internal/repository"
	"itk/internal/service"
	"itk/internal/worker"
)

func main() {
	cfg := config.Load()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)
	log.Printf("DSN: host=%s port=%s db=%s user=%s\n", cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBUser)

	db := waitForDB(dsn, 60*time.Second)
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := migrations.Run(ctx, db); err != nil {
		log.Fatalf("Migration error: %v", err)
	}
	log.Println("Migrations applied")

	repo := repository.New(db)
	svc := service.New(repo)
	chanSize := cfg.WorkerChannelSize
	ttl := cfg.WorkerIdleTTL
	wm := worker.New(svc, chanSize, ttl)

	router := httpapi.NewRouter(svc, wm)

	addr := ":" + cfg.AppPort
	log.Printf("Starting HTTP server on %s\n", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("http server failed: %v", err)
	}
}

func waitForDB(dsn string, timeout time.Duration) *sql.DB {
	deadline := time.Now().Add(timeout)
	var db *sql.DB
	var err error

	for time.Now().Before(deadline) {
		db, err = sql.Open("pgx", dsn)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			return db
		}
		log.Printf("waiting for db: %v", err)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("could not connect to db: %v", err)
	return nil
}
