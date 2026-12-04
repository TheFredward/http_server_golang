package auth

import (
	"fmt"
	"net/http"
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
	if sigString != "" {
		fmt.Println("Created token")
	}
}

func TestValidateJWT(t *testing.T) {
	userId := uuid.New()
	jwtTests := []struct {
		name         string
		signSecret   string
		validateWith string
		expiresIn    time.Duration
		wantErr      bool
	}{
		{"valid token", "Secret-code", "Secret-code", time.Minute, false},
		{"expired token", "Secret-code", "Secret-code", -time.Minute, true},
		{"wrong secret", "Secret-code", "other-secret", time.Minute, true},
	}
	for _, tt := range jwtTests {
		t.Run(tt.name, func(t *testing.T) {
			sigString, err := MakeJWT(userId, tt.signSecret, tt.expiresIn)
			if err != nil {
				t.Fatalf("Failed to create token: %v", err)
			}
			foundUserId, err := ValidateJWT(sigString, tt.validateWith)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Failed to vaildate JWT: %v, want Error: %v", err, tt.wantErr)
			}
			if !tt.wantErr && foundUserId != userId {
				t.Errorf("got: %v, want: %v", foundUserId, userId)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name        string
		header      string
		inputToken  string
		outputToken string
		wantErr     bool
	}{
		{"Valid header", "Authorization", "token", "token", false},
		{"Missing Header", "", "token", "token", true},
		{"Extra whitespace in token", "Authorization", "  token   ", "token", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headerReq := make(http.Header)
			if tt.header != "" {
				headerReq.Set(tt.header, "Bearer "+tt.inputToken)
			}
			token, err := GetBearerToken(headerReq)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetBearerToken Failed: %v", err)
			}
			if !tt.wantErr {
				if token != tt.outputToken {
					t.Fatalf("Tokens did not match, found: %q expected: %q", token, tt.outputToken)
				}
			}
		})
	}
}
