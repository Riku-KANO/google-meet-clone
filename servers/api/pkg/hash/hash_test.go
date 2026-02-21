package hash

import "testing"

func TestHashPassword(t *testing.T) {
	password := "mySecretToken123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == password {
		t.Errorf("Hash should not be equal to original password")
	}

	if !CheckPasswordHash(password, hash) {
		t.Errorf("CheckPasswordHash failed for correct password")
	}

	if CheckPasswordHash("wrongPassword", hash) {
		t.Errorf("CheckPasswordHash succeeded for incorrect password")
	}
}
