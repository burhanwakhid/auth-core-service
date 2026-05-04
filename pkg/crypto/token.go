package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

func GenerateRandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return b, nil
}

func GenerateRandomString(n int) (string, error) {
	bytes, err := GenerateRandomBytes(n)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes)[:n], nil
}

func GenerateSecureToken(length int) (string, error) {
	bytes, err := GenerateRandomBytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

func GenerateTokenWithHash(length int) (token string, hash string, err error) {
	tokenBytes, err := GenerateRandomBytes(length)
	if err != nil {
		return "", "", err
	}

	token = base64.URLEncoding.EncodeToString(tokenBytes)
	hash = HashToken(token)

	return token, hash, nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func GenerateDeviceID() (string, error) {
	return GenerateSecureToken(16)
}

func GenerateRefreshToken() (token string, hash string, err error) {
	return GenerateTokenWithHash(32)
}

func GenerateEmailToken() (token string, hash string, err error) {
	return GenerateTokenWithHash(32)
}

func GenerateResetToken() (token string, hash string, err error) {
	return GenerateTokenWithHash(32)
}
