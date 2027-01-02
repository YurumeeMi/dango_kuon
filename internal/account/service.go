package account

import (
	"context"
	"fmt"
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
		return nil, fmt.Errorf("username: %w", err)
	}

	email, err = ValidateEmail(email)
	if err != nil {
		return nil, fmt.Errorf("email: %w", err)
	}

	if err := ValidatePassword(password); err != nil {
		return nil, fmt.Errorf("password: %w", err)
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
