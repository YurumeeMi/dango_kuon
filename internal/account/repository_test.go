package account

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"dango_kuon/internal/database"

	"github.com/joho/godotenv"
)

func testRepository(t *testing.T) (*Repository, context.Context) {
	t.Helper()

	if err := godotenv.Load("../../.env"); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}

	url := os.Getenv("DB_URL")
	if url == "" {
		t.Fatal("DB_URL is missing")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	t.Cleanup(cancel)

	db, err := database.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	return NewRepository(db), ctx
}

func randomSuffix(t *testing.T) string {
	t.Helper()

	data := make([]byte, 6)

	if _, err := rand.Read(data); err != nil {
		t.Fatal(err)
	}

	return hex.EncodeToString(data)
}

func TestRepositoryCreateAndGet(t *testing.T) {
	repo, ctx := testRepository(t)

	suffix := randomSuffix(t)
	username := "Test" + suffix
	email := suffix + "@example.com"

	hash, err := HashPassword("DangoTestPassword2027!")
	if err != nil {
		t.Fatal(err)
	}

	account, err := repo.Create(ctx, username, email, hash)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		_, err := repo.db.Exec(cleanupCtx,
			"DELETE FROM accounts WHERE id = $1",
			account.ID,
		)
		if err != nil {
			t.Error(err)
		}
	})

	if account.ID == "" {
		t.Fatal("missing account ID")
	}

	if account.Username != username || account.Email != email {
		t.Fatal("incorrect account information")
	}

	if account.CreatedAt.IsZero() || account.UpdatedAt.IsZero() {
		t.Fatal("missing timestamps")
	}

	if account.LastLoginAt != nil {
		t.Error("new account should have no previous login")
	}

	found, err := repo.GetByID(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}

	if found.ID != account.ID ||
		found.Username != username ||
		found.Email != email {
		t.Fatal("retrieved account mismatch")
	}

	t.Log("Account created and retrieved successfully")
}

func TestRepositoryDuplicates(t *testing.T) {
	repo, ctx := testRepository(t)

	suffix := randomSuffix(t)
	username := "Test" + suffix
	email := suffix + "@example.com"

	hash, err := HashPassword("DangoTestPassword2027!")
	if err != nil {
		t.Fatal(err)
	}

	account, err := repo.Create(ctx, username, email, hash)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		_, err := repo.db.Exec(cleanupCtx,
			"DELETE FROM accounts WHERE id = $1",
			account.ID,
		)
		if err != nil {
			t.Error(err)
		}
	})

	tests := []struct {
		name     string
		username string
		email    string
		expected error
	}{
		{
			"Duplicate username",
			username,
			"other" + email,
			ErrUsernameTaken,
		},
		{
			"Duplicate email",
			"Other" + suffix,
			email,
			ErrEmailTaken,
		},
		{
			"Case insensitive username",
			strings.ToUpper(username),
			"upper" + email,
			ErrUsernameTaken,
		},
		{
			"Case insensitive email",
			"Upper" + suffix,
			strings.ToUpper(email),
			ErrEmailTaken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created, err := repo.Create(
				ctx,
				tt.username,
				tt.email,
				hash,
			)

			if created != nil {
				_, cleanupErr := repo.db.Exec(ctx,
					"DELETE FROM accounts WHERE id = $1",
					created.ID,
				)
				if cleanupErr != nil {
					t.Error(cleanupErr)
				}
			}

			if !errors.Is(err, tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, err)
			}
		})
	}
}

func TestRepositoryAccountNotFound(t *testing.T) {
	repo, ctx := testRepository(t)

	account, err := repo.GetByID(
		ctx,
		"00000000-0000-0000-0000-000000000000",
	)

	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected account not found, got %v", err)
	}

	if account != nil {
		t.Fatal("expected nil account")
	}
}
