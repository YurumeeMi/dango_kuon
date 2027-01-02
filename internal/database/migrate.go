package database

import (
	"context"
	"embed"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
//go:embed migrations/*.sql
var migrations embed.FS

func Migrate(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(731042)`)
	if err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}

	_, err = tx.Exec(ctx, `
	   CREATE TABLE IF NOT EXISTS schema_migrations (
	   version TEXT PRIMARY KEY, 
	   applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	   )
	`)
	if err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}

	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		version := file.Name()

		var applied bool

		err := tx.QueryRow(ctx, `
		    SELECT EXISTS (
			   SELECT 1 FROM schema_migrations
			   WHERE version = $1)
			   `, version).Scan(&applied)

		if err != nil {
			return fmt.Errorf("check migration: %w", err)
		}

		if applied {
			continue
		}

		query, err := migrations.ReadFile("migrations/" + version)
		if err != nil {
			return fmt.Errorf("read %s: %w", version, err)
		}

		log.Printf("Applying migration: %s", version)

		if _, err := tx.Exec(ctx, string(query)); err != nil {
			return fmt.Errorf("execute %s: %w", version, err)
		}

		_, err = tx.Exec(ctx, `
			      INSERT INTO schema_migrations (version)
				  VALUES ($1)`, version)

		if err != nil {
			return fmt.Errorf("record migration: %w", err)
		}

	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}

	return nil
}
