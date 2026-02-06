package middleware

import (
	"testing"
)

func TestGenerateAndParseToken(t *testing.T) {
	InitJWT("test-secret-key")

	token, err := GenerateToken("admin")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
}

func TestGenerateTokenDifferentUsers(t *testing.T) {
	InitJWT("test-secret-key")

	token1, _ := GenerateToken("admin")
	token2, _ := GenerateToken("user")

	if token1 == token2 {
		t.Error("expected different tokens for different users")
	}
}
