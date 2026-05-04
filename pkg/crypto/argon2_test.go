package crypto_test

import (
	"strings"
	"testing"

	"github.com/burhon94/auth-core-service/pkg/crypto"
)

func TestArgon2Hasher_HashPassword(t *testing.T) {
	hasher := crypto.NewArgon2Hasher(nil)

	tests := []struct {
		name     string
		password string
	}{
		{"simple password", "password123"},
		{"complex password", "P@ssw0rd!#$%^&*()"},
		{"long password", strings.Repeat("a", 100)},
		{"unicode password", "密码パスワード"},
		{"empty password", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := hasher.HashPassword(tt.password)
			if err != nil {
				t.Fatalf("HashPassword() error = %v", err)
			}

			if hash == "" {
				t.Error("HashPassword() returned empty hash")
			}

			if !strings.HasPrefix(hash, "$argon2id$") {
				t.Errorf("HashPassword() hash format invalid, got = %v", hash)
			}
		})
	}
}

func TestArgon2Hasher_VerifyPassword(t *testing.T) {
	hasher := crypto.NewArgon2Hasher(nil)
	password := "testPassword123"

	hash, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
		wantErr  bool
	}{
		{"correct password", password, hash, true, false},
		{"wrong password", "wrongPassword", hash, false, false},
		{"empty password", "", hash, false, false},
		{"invalid hash format", password, "invalid", false, true},
		{"empty hash", password, "", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := hasher.VerifyPassword(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("VerifyPassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("VerifyPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestArgon2Hasher_UniqueHashes(t *testing.T) {
	hasher := crypto.NewArgon2Hasher(nil)
	password := "samePassword"

	hash1, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	hash2, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if hash1 == hash2 {
		t.Error("Same password should produce different hashes due to random salt")
	}

	match1, _ := hasher.VerifyPassword(password, hash1)
	match2, _ := hasher.VerifyPassword(password, hash2)

	if !match1 || !match2 {
		t.Error("Both hashes should verify the same password")
	}
}

func TestArgon2Hasher_CustomParams(t *testing.T) {
	params := &crypto.Argon2Params{
		Memory:      32 * 1024,
		Iterations:  2,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
	hasher := crypto.NewArgon2Hasher(params)
	password := "testPassword"

	hash, err := hasher.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	match, err := hasher.VerifyPassword(password, hash)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}

	if !match {
		t.Error("Password should match with custom params")
	}
}

func TestArgon2Hasher_NeedsRehash(t *testing.T) {
	params := &crypto.Argon2Params{
		Memory:      32 * 1024,
		Iterations:  2,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
	hasher := crypto.NewArgon2Hasher(params)

	hash, _ := hasher.HashPassword("password")

	newParams := &crypto.Argon2Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
	newHasher := crypto.NewArgon2Hasher(newParams)

	if !newHasher.NeedsRehash(hash) {
		t.Error("Hash with different params should need rehash")
	}

	if hasher.NeedsRehash(hash) {
		t.Error("Hash with same params should not need rehash")
	}
}

func BenchmarkArgon2Hasher_HashPassword(b *testing.B) {
	hasher := crypto.NewArgon2Hasher(nil)
	password := "benchmarkPassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = hasher.HashPassword(password)
	}
}

func BenchmarkArgon2Hasher_VerifyPassword(b *testing.B) {
	hasher := crypto.NewArgon2Hasher(nil)
	password := "benchmarkPassword123"
	hash, _ := hasher.HashPassword(password)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = hasher.VerifyPassword(password, hash)
	}
}
