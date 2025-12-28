package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

type SessionData struct {
	GitHubID       string    `json:"github_id"`
	GitHubUsername string    `json:"github_username"`
	ExpiresAt      time.Time `json:"expires_at"`
}

func main() {
	// Default HMAC key used when SESSION_HMAC_KEY is not set
	hmacKey := []byte("default-development-hmac-key-change-in-production")

	// Create session for our test user
	data := SessionData{
		GitHubID:       "12345",
		GitHubUsername: "testuser",
		ExpiresAt:      time.Now().Add(30 * 24 * time.Hour),
	}

	jsonData, _ := json.Marshal(data)
	encoded := base64.URLEncoding.EncodeToString(jsonData)

	// Create HMAC signature
	h := hmac.New(sha256.New, hmacKey)
	h.Write([]byte(encoded))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	cookieValue := encoded + "." + signature

	fmt.Printf("Session cookie for testuser:\n")
	fmt.Printf("seigo_session=%s\n", cookieValue)
	fmt.Printf("\nUse with curl:\n")
	fmt.Printf("curl -H 'Cookie: seigo_session=%s' http://127.0.0.1:8080/admin\n", cookieValue)
}
