package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

var (
	ErrUsernameTaken   = errors.New("username already taken")
	ErrEmailTaken      = errors.New("email already registered")
	ErrAccountNotFound = errors.New("account not found")
)

func (r *Repository) Create(
	ctx context.Context,
	username string,
	email string,
	passwordHash string,
) (*Account, error) {
	var account Account

	err := r.db.QueryRow(ctx, `
		INSERT INTO accounts (
			username,
			email,
			password_hash
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			username,
			email,
			created_at,
			updated_at,
			last_login_at
	`, username, email, passwordHash).Scan(
		&account.ID,
		&account.Username,
		&account.Email,
		&account.CreatedAt,
		&account.UpdatedAt,
		&account.LastLoginAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "accounts_username_unique":
				return nil, ErrUsernameTaken

			case "accounts_email_unique":
				return nil, ErrEmailTaken
			}
		}

		return nil, fmt.Errorf("create account: %w", err)
	}

	return &account, nil
}
func (r *Repository) GetByID(
	ctx context.Context,
	id string,
) (*Account, error) {
	var account Account

	err := r.db.QueryRow(ctx, `
		SELECT
			id,
			username,
			email,
			created_at,
			updated_at,
			last_login_at
		FROM accounts
		WHERE id = $1
	`, id).Scan(
		&account.ID,
		&account.Username,
		&account.Email,
		&account.CreatedAt,
		&account.UpdatedAt,
		&account.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}

		return nil, fmt.Errorf("get account: %w", err)
	}

	return &account, nil
}

func (r *Repository) getCredentialsByEmail(
	ctx context.Context,
	email string,
) (*Account, string, error) {
	var account Account
	var passwordHash string

	err := r.db.QueryRow(ctx, `
	SELECT
			id,
			username,
			email,
			created_at,
			updated_at,
			last_login_at,
			password_hash
		FROM accounts
		WHERE LOWER(email) = LOWER($1)
	`, email).Scan(
		&account.ID,
		&account.Username,
		&account.Email,
		&account.CreatedAt,
		&account.UpdatedAt,
		&account.LastLoginAt,
		&passwordHash,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrAccountNotFound
		}

		return nil, "", fmt.Errorf(
			"get account credentials: %w", err,
		)
	}

	return &account, passwordHash, nil
}

func (r *Repository) updateLastLogin(
	ctx context.Context,
	id string,
) error {
	result, err := r.db.Exec(ctx, `
		UPDATE accounts
		SET last_login_at = NOW()
		WHERE id = $1
	`, id)

	if err != nil {
		return fmt.Errorf("update last login: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrAccountNotFound
	}

	return nil
}
