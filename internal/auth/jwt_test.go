package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidToken(t *testing.T) {
	userID := uuid.New()
	result, err := MakeJWT(userID, "secret", time.Hour)
	if err != nil {
		t.Fatalf("error making jwt: %v", err)
		return
	}
	gottenID, err := ValidateJWT(result, "secret")
	if err != nil {
		t.Fatalf("error validating jwt: %v", err)
	}
	if gottenID != userID {
		t.Fatalf("Not matching\token1: %v\ntoken2: %v\n", gottenID, userID)
	}
}

func TestInvalidToken(t *testing.T) {
	userID := uuid.New()
	initialToken, err := MakeJWT(userID, "secret", time.Hour)
	if err != nil {
		t.Fatalf("error making jwt: %v", err)
	}
	_, err = ValidateJWT(initialToken, "wrong-secret")
	if err == nil {
		t.Fatalf("error should not be nil")
	}
}

func TestExpiredToken(t *testing.T) {
	userID := uuid.New()
	initialToken, err := MakeJWT(userID, "secret", (-time.Hour))
	if err != nil {
		t.Fatalf("error creating token: %v\n", err)
	}
	valResult, err := ValidateJWT(initialToken, "secret")
	if err == nil {
		t.Fatalf("Expected error: %v\n", valResult)
	}
}
