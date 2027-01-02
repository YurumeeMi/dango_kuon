package account

import (
	"context"
	"errors"
	"fmt"
)

var ErrInvalidRegistration = errors.New("invalid registration")
var ErrInvalidCredentials = errors.New(
	"invalid email or password",
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Register(
	ctx context.Context,
	username string,
	email string,
	password string,
) (*Account, error) {
	username, err := ValidateUsername(username)
	if err != nil {
		return nil, fmt.Errorf("%w username: %w", ErrInvalidRegistration, err)
	}

	email, err = ValidateEmail(email)
	if err != nil {
		return nil, fmt.Errorf("%w email: %w", ErrInvalidRegistration, err)
	}

	if err := ValidatePassword(password); err != nil {
		return nil, fmt.Errorf("%w password: %w", ErrInvalidRegistration, err)
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	account, err := s.repo.Create(
		ctx,
		username,
		email,
		hash,
	)

	if err != nil {
		return nil, fmt.Errorf("register account: %w", err)
	}

	return account, nil
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*Account, error) {
	email, err := ValidateEmail(email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	account, hash, err := s.repo.getCredentialsByEmail(
		ctx,
		email,
	)

	if errors.Is(err, ErrAccountNotFound) {
		_, hashErr := HashPassword(password)
		if hashErr != nil {
			return nil, hashErr
		}

		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, fmt.Errorf("login lookup: %w", err)
	}

	match, err := VerifyPassword(password, hash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}

	if !match {
		return nil, ErrInvalidCredentials
	}

	if err := s.repo.updateLastLogin(ctx, account.ID); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, account.ID)
}
