package account

import (
	"errors"

	"github.com/alexedwards/argon2id"
)

const MaxConcurrentHashes = 4

var hashSlots = make(chan struct{}, MaxConcurrentHashes)
var ErrHashBusy = errors.New(
	"authentication service is busy",
)
var passwordParams = &argon2id.Params{
	Memory:      32 * 1024,
	Iterations:  3,
	Parallelism: 1,
	SaltLength:  16,
	KeyLength:   32,
}

func HashPassword(password string) (string, error) {
	select {
	case hashSlots <- struct{}{}:
		defer func() { <-hashSlots }()
	default:
		return "", ErrHashBusy
	}

	return argon2id.CreateHash(password, passwordParams)
}

func VerifyPassword(password, hash string) (bool, error) {
	select {
	case hashSlots <- struct{}{}:
		defer func() { <-hashSlots }()
	default:
		return false, ErrHashBusy
	}

	return argon2id.ComparePasswordAndHash(password, hash)
}
