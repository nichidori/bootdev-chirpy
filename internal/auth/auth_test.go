package auth

import (
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("password123")
	if err != nil {
		t.Errorf("HashPassword returned an error: %v", err)
	}
	if hash == "" {
		t.Errorf("HashPassword returned an empty hash")
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("HashPassword returned hash without argon2id prefix: %s", hash)
	}
}

func TestCheckPasswordHash_Valid(t *testing.T) {
	password := "mySecurePassword123!"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	match, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Errorf("CheckPasswordHash returned an error: %v", err)
	}
	if !match {
		t.Errorf("CheckPasswordHash returned false for the correct password")
	}
}

func TestCheckPasswordHash_Invalid(t *testing.T) {
	password := "correctPassword"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	match, err := CheckPasswordHash("wrongPassword", hash)
	if err != nil {
		t.Errorf("CheckPasswordHash returned an error: %v", err)
	}
	if match {
		t.Errorf("CheckPasswordHash returned true for an incorrect password")
	}
}

func TestCheckPasswordHash_InvalidHash(t *testing.T) {
	match, err := CheckPasswordHash("password", "not-a-valid-hash")
	if err == nil {
		t.Errorf("CheckPasswordHash should return an error for an invalid hash")
	}
	if match {
		t.Errorf("CheckPasswordHash returned true for an invalid hash")
	}
}

func TestHashPassword_EmptyString(t *testing.T) {
	hash, err := HashPassword("")
	if err != nil {
		t.Errorf("HashPassword returned an error for empty string: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("HashPassword returned hash without argon2id prefix for empty string: %s", hash)
	}
}
