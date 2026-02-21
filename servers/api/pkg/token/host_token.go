package token

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateHostToken creates a secure random token (e.g., 32 characters hex).
func GenerateHostToken() (string, error) {
	bytes := make([]byte, 16) // 16 bytes = 32 hex chars
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
