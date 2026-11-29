package main

import (
	"fmt"
	"testing"

	"github.com/TheFredward/http_server_golang/internal/auth"
)

func TestCheckHash(t *testing.T) {
	msg := "pass"
	respHash, err := auth.HashPassword(msg)
	if err != nil {
		t.Errorf(`HashPassword failed: %v`, err)
	}
	hashTest, err := auth.CheckPasswordHahs(msg, respHash)
	if !hashTest || err != nil {
		t.Errorf(`Hash check failed: %v`, err)
	}
	fmt.Println("Hash passed!")
}
