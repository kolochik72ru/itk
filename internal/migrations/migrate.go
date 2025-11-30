package migrations

import (
	"context"
	"database/sql"
	"log"
)

var schema = []string{
	`
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
`,
	`
CREATE TABLE IF NOT EXISTS wallets (
    id uuid PRIMARY KEY,
    balance bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
`,
	`
CREATE TABLE IF NOT EXISTS wallet_operations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id uuid NOT NULL REFERENCES wallets(id),
    op_type text NOT NULL,
    amount bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
`,
}

func Run(ctx context.Context, db *sql.DB) error {
	for i, q := range schema {
		_, err := db.ExecContext(ctx, q)
		if err != nil {
			log.Printf("migration failed at index %d: %v", i, err)
			return err
		}
	}
	return nil
}
