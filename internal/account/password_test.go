package account

import "testing"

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
