package crypto_test

import (
	"testing"

	"github.com/burhon94/auth-core-service/pkg/crypto"
)

func TestGenerateRandomBytes(t *testing.T) {
	tests := []struct {
		name   string
		length int
	}{
		{"16 bytes", 16},
		{"32 bytes", 32},
		{"64 bytes", 64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bytes, err := crypto.GenerateRandomBytes(tt.length)
			if err != nil {
				t.Fatalf("GenerateRandomBytes() error = %v", err)
			}

			if len(bytes) != tt.length {
				t.Errorf("GenerateRandomBytes() length = %d, want %d", len(bytes), tt.length)
			}
		})
	}
}

func TestGenerateRandomBytes_Unique(t *testing.T) {
	bytes1, _ := crypto.GenerateRandomBytes(32)
	bytes2, _ := crypto.GenerateRandomBytes(32)

	if string(bytes1) == string(bytes2) {
		t.Error("Two calls should produce different random bytes")
	}
}

func TestGenerateSecureToken(t *testing.T) {
	token, err := crypto.GenerateSecureToken(32)
	if err != nil {
		t.Fatalf("GenerateSecureToken() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateSecureToken() returned empty token")
	}

	if len(token) < 32 {
		t.Errorf("GenerateSecureToken() token too short, got %d chars", len(token))
	}
}

func TestGenerateTokenWithHash(t *testing.T) {
	token, hash, err := crypto.GenerateTokenWithHash(32)
	if err != nil {
		t.Fatalf("GenerateTokenWithHash() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateTokenWithHash() returned empty token")
	}

	if hash == "" {
		t.Error("GenerateTokenWithHash() returned empty hash")
	}

	if token == hash {
		t.Error("Token and hash should be different")
	}

	computedHash := crypto.HashToken(token)
	if computedHash != hash {
		t.Error("HashToken should produce the same hash")
	}
}

func TestHashToken(t *testing.T) {
	token := "test-token-12345"

	hash1 := crypto.HashToken(token)
	hash2 := crypto.HashToken(token)

	if hash1 != hash2 {
		t.Error("Same token should produce same hash")
	}

	if len(hash1) != 64 {
		t.Errorf("SHA256 hash should be 64 hex characters, got %d", len(hash1))
	}

	differentHash := crypto.HashToken("different-token")
	if hash1 == differentHash {
		t.Error("Different tokens should produce different hashes")
	}
}

func TestGenerateDeviceID(t *testing.T) {
	deviceID, err := crypto.GenerateDeviceID()
	if err != nil {
		t.Fatalf("GenerateDeviceID() error = %v", err)
	}

	if deviceID == "" {
		t.Error("GenerateDeviceID() returned empty device ID")
	}

	deviceID2, _ := crypto.GenerateDeviceID()
	if deviceID == deviceID2 {
		t.Error("Two device IDs should be unique")
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	token, hash, err := crypto.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateRefreshToken() returned empty token")
	}

	if hash == "" {
		t.Error("GenerateRefreshToken() returned empty hash")
	}

	computedHash := crypto.HashToken(token)
	if computedHash != hash {
		t.Error("Hash should match computed hash")
	}
}

func TestGenerateEmailToken(t *testing.T) {
	token, hash, err := crypto.GenerateEmailToken()
	if err != nil {
		t.Fatalf("GenerateEmailToken() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateEmailToken() returned empty token")
	}

	if hash == "" {
		t.Error("GenerateEmailToken() returned empty hash")
	}
}

func TestGenerateResetToken(t *testing.T) {
	token, hash, err := crypto.GenerateResetToken()
	if err != nil {
		t.Fatalf("GenerateResetToken() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateResetToken() returned empty token")
	}

	if hash == "" {
		t.Error("GenerateResetToken() returned empty hash")
	}
}

func BenchmarkHashToken(b *testing.B) {
	token := "benchmark-token-12345678901234567890"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = crypto.HashToken(token)
	}
}

func BenchmarkGenerateRefreshToken(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = crypto.GenerateRefreshToken()
	}
}
