package main

import (
	"context"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
)

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	candidates := []string{
		"migrations/001_init.sql",
		filepath.Join("..", "..", "migrations", "001_init.sql"),
	}
	var sql []byte
	var err error
	for _, p := range candidates {
		sql, err = os.ReadFile(p)
		if err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, string(sql))
	return err
}
