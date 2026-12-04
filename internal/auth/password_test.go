package auth

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCheckHash(t *testing.T) {
	msg := "pass"
	respHash, err := HashPassword(msg)
	if err != nil {
		t.Errorf(`HashPassword failed: %v`, err)
	}
	hashTest, err := CheckPasswordHahs(msg, respHash)
	if !hashTest || err != nil {
		t.Errorf(`Hash check failed: %v`, err)
	}
	fmt.Println("Hash passed!")
}

func TestCreateJWT(t *testing.T) {
	userId := uuid.New()
	expires, err := time.ParseDuration("1m")
	if err != nil {
		t.Errorf("Failed to create epxire time: %v", err)
		return
	}
	sigString, err := MakeJWT(userId, "Secret-code", expires)
	if err != nil {
		t.Errorf("Failed to create signature string: %v", err)
	}
	fmt.Println("Created the following sigKey: ", sigString)
}

func TestValidateJWT(t *testing.T) {
	userId := uuid.New()
	expires := time.Minute
	sigString, err := MakeJWT(userId, "Secret-code", expires)
	if err != nil {
		t.Fatalf("Failed to create signature string: %v", err)
	}
	foundUserId, err := ValidateJWT(sigString, "Secret-code")
	if err != nil {
		t.Fatalf("Failed to vaildate JWT: %v", err)
	}
	if userId != foundUserId {
		t.Errorf("userId: %v, foundUserId: %v", userId, foundUserId)
	}

}
