package account

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRegister(t *testing.T) {
	repo, ctx := testRepository(t)
	service := NewService(repo)

	suffix := randomSuffix(t)

	username := "Yumee" + suffix
	email := suffix + "@example.com"
	password := "DangoTestPassword2027!"

	account, err := service.Register(
		ctx,
		"  "+username+"  ",
		strings.ToUpper(email),
		password,
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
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

	if account.Username != username {
		t.Error("username normalization failed")
	}

	if account.Email != email {
		t.Error("email normalization failed")
	}

	var storedHash string

	err = repo.db.QueryRow(ctx, `
		SELECT password_hash
		FROM accounts
		WHERE id = $1
	`, account.ID).Scan(&storedHash)

	if err != nil {
		t.Fatal(err)
	}

	if storedHash == password {
		t.Fatal("plaintext password stored")
	}

	if !strings.HasPrefix(storedHash, "$argon2id$") {
		t.Fatal("unexpected password hash format")
	}

	match, err := VerifyPassword(password, storedHash)
	if err != nil {
		t.Fatal(err)
	}

	if !match {
		t.Fatal("stored password verification failed")
	}

	t.Log("Registration successful")
	t.Log("Username and email normalized")
	t.Log("Argon2id hash verified")
}

func TestRegisterInvalidInput(t *testing.T) {
	repo, ctx := testRepository(t)
	service := NewService(repo)

	suffix := randomSuffix(t)
	username := "Test" + suffix
	email := suffix + "@example.com"
	password := "DangoTestPassword2027!"

	tests := []struct {
		name string
		user string
		mail string
		pass string
	}{
		{"Empty username", "", email, password},
		{"Short username", "ab", email, password},
		{"Invalid username", "Test@", email, password},
		{"Invalid email", username, "invalid", password},
		{"Empty email", username, "", password},
		{"Short password", username, email, "123"},
		{"Empty password", username, email, ""},
		{"Long password", username, email, strings.Repeat("a", 129)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := service.Register(
				ctx,
				tt.user,
				tt.mail,
				tt.pass,
			)

			if account != nil {
				_, cleanupErr := repo.db.Exec(ctx,
					"DELETE FROM accounts WHERE id = $1",
					account.ID,
				)

				if cleanupErr != nil {
					t.Error(cleanupErr)
				}

				t.Fatal("invalid account created")
			}

			if err == nil {
				t.Fatal("expected validation error")
			}

			if errors.Is(err, ErrUsernameTaken) ||
				errors.Is(err, ErrEmailTaken) {
				t.Fatal("invalid input reached duplicate checking")
			}
		})
	}
}
