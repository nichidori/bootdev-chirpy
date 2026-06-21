package auth

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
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

func TestValidateJWT_Valid(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"
	tokenString, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	parsedID, err := ValidateJWT(tokenString, secret)
	if err != nil {
		t.Errorf("ValidateJWT failed for valid token: %v", err)
	}
	if parsedID != userID {
		t.Errorf("ValidateJWT returned wrong user ID: got %v, want %v", parsedID, userID)
	}
}

func TestValidateJWT_Expired(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"
	tokenString, err := MakeJWT(userID, secret, -time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(tokenString, secret)
	if err == nil {
		t.Errorf("ValidateJWT should return an error for an expired token")
	}
}

func TestValidateJWT_WrongSecret(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"
	tokenString, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(tokenString, "wrong-secret")
	if err == nil {
		t.Errorf("ValidateJWT should return an error for a token signed with the wrong secret")
	}
}

func TestGetBearerToken_Valid(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer mytoken123")

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Errorf("GetBearerToken returned an error: %v", err)
	}
	if token != "mytoken123" {
		t.Errorf("GetBearerToken returned wrong token: got %q, want %q", token, "mytoken123")
	}
}

func TestGetBearerToken_NoHeader(t *testing.T) {
	headers := http.Header{}

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Errorf("GetBearerToken should return an error when Authorization header is missing")
	}
}

func TestGetBearerToken_Malformed(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Basic abc")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Errorf("GetBearerToken should return an error for a non-Bearer Authorization header")
	}
}

func TestGetBearerToken_MissingToken(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Errorf("GetBearerToken should return an error when no token is present after Bearer")
	}
}

func TestMakeRefreshToken_Length(t *testing.T) {
	token := MakeRefreshToken()
	if len(token) != 64 {
		t.Errorf("MakeRefreshToken should return 64 characters long hex string")
	}
}
