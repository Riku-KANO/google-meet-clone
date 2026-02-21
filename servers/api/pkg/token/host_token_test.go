package token

import "testing"

func TestGenerateHostToken(t *testing.T) {
	token, err := GenerateHostToken()
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}
	if len(token) != 32 {
		t.Errorf("Expected token length to be 32, got %d", len(token))
	}

	token2, _ := GenerateHostToken()
	if token == token2 {
		t.Errorf("GenerateHostToken() generated same token twice: %v", token)
	}
}
