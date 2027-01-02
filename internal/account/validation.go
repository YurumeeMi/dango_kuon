package account

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func ValidateUsername(username string) (string, error) {
	username = strings.TrimSpace(username)
	username = norm.NFC.String(username)

	length := utf8.RuneCountInString(username)

	if length < 3 || length > 24 {
		return "", errors.New(
			"username must be between 3 and 24 characters",
		)
	}
	for i, char := range username {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			continue
		}

		if i > 0 && (char == '_' || unicode.IsMark(char)) {
			continue
		}

		return "", errors.New("invalid username character")
	}

	return username, nil
}

func ValidateEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	email = strings.ToLower(email)

	if len(email) == 0 || len(email) > 254 {
		return "", errors.New("invalid email length")
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", errors.New("invalid email address")
	}

	return email, nil
}

func ValidatePassword(password string) error {
	if !utf8.ValidString(password) {
		return errors.New("invalid password encoding")
	}

	length := utf8.RuneCountInString(password)

	if length < 15 {
		return errors.New("password must contain at least 15 characters")
	}

	if length > 128 {

		return errors.New("password cannot exceed 128 characters")
	}

	return nil
}
