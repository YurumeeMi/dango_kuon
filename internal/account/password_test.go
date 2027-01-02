package account

import (
	"errors"
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "DangoKuon@2027"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == "" {
		t.Fatal("empty password hash")
	}

	if hash == password {
		t.Fatal("password stored as plaintext")
	}
}

func TestVerifyPassword(t *testing.T) {
	password := "DangoKuon@2027"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	match, err := VerifyPassword(password, hash)
	if err != nil {
		t.Fatal(err)
	}

	if !match {
		t.Fatal("correct password rejected")
	}
}

func TestIncorrectPassword(t *testing.T) {
	hash, err := HashPassword("DangoKuon@2027")
	if err != nil {
		t.Fatal(err)
	}

	match, err := VerifyPassword("WrongPassword", hash)
	if err != nil {
		t.Fatal(err)
	}

	if match {
		t.Fatal("incorrect password accepted")
	}
}

func TestUniqueSalt(t *testing.T) {
	password := "DangoKuon@2027"

	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	second, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Fatal("identical hashes generated")
	}
}

func TestMalformedHash(t *testing.T) {
	match, err := VerifyPassword("password", "invalid-hash")

	if err == nil {
		t.Fatal("expected an error")
	}

	if match {
		t.Fatal("malformed hash accepted")
	}
}

func BenchmarkHashPassword(b *testing.B) {
	for b.Loop() {
		_, err := HashPassword("DangoKuon@2027")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestHashConcurrencyLimit(t *testing.T) {
	for i := 0; i < MaxConcurrentHashes; i++ {
		hashSlots <- struct{}{}
	}

	defer func() {
		for i := 0; i < MaxConcurrentHashes; i++ {
			<-hashSlots
		}
	}()

	_, err := HashPassword("DangoTestPassword2027!")

	if !errors.Is(err, ErrHashBusy) {
		t.Fatalf("expected ErrHashBusy, got %v", err)
	}

	match, err := VerifyPassword(
		"DangoTestPassword2027!",
		"unused",
	)

	if !errors.Is(err, ErrHashBusy) {
		t.Fatalf("expected ErrHashBusy, got %v", err)
	}

	if match {
		t.Fatal("verification succeeded while busy")
	}
}

func TestHashSlotRecovery(t *testing.T) {
	hash, err := HashPassword("DangoTestPassword2027!")
	if err != nil {
		t.Fatal(err)
	}

	if len(hashSlots) != 0 {
		t.Fatal("hashing slot was not released")
	}

	match, err := VerifyPassword(
		"DangoTestPassword2027!",
		hash,
	)

	if err != nil || !match {
		t.Fatal("password verification failed")
	}

	if len(hashSlots) != 0 {
		t.Fatal("verification slot was not released")
	}
}

func TestHashSlotErrorRecovery(t *testing.T) {
	_, err := VerifyPassword("password", "invalid-hash")

	if err == nil {
		t.Fatal("expected malformed hash error")
	}

	if len(hashSlots) != 0 {
		t.Fatal("slot leaked after verification error")
	}
}
