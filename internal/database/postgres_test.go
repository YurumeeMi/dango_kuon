package database

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestDatabaseConnection(t *testing.T) {
	url := os.Getenv("DATABASE_URL")

	if url == "" {
		t.Skip("DATABASE_URL is not configured")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var user string
	var db string

	err = pool.QueryRow(
		ctx,
		"SELECT current_user, current_database()",
	).Scan(&user, &db)

	if err != nil {
		t.Fatal(err)
	}

	if user != "dango" {
		t.Fatalf("unexpected database user: %s", user)
	}

	if db != "dango_kuon" {
		t.Fatalf("unexpected database: %s", db)
	}

	t.Logf("Connected as: %s", user)
	t.Logf("Database: %s", db)
	t.Logf("Maximum connections: %d", pool.Stat().MaxConns())
}
