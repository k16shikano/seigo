package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net/http"
	"time"
)

const (
	csrfNonceLen = 16
	csrfTimeLen  = 8
	csrfHMACLen  = sha256.Size
	csrfRawLen   = csrfNonceLen + csrfTimeLen + csrfHMACLen
	csrfValidFor = 4 * time.Hour
)

// CSRFManager issues HMAC-signed tokens that need no server-side storage.
// Tokens remain valid until csrfValidFor elapses (reusable for double-submit, multiple tabs, multi-instance deploys).
type CSRFManager struct {
	key []byte
}

// NewCSRFManager builds a signer. Use the same secret strength as the session HMAC key.
func NewCSRFManager(hmacKey string) *CSRFManager {
	return &CSRFManager{key: []byte(hmacKey)}
}

// GenerateToken returns a new signed token.
func (m *CSRFManager) GenerateToken() (string, error) {
	if len(m.key) == 0 {
		return "", errors.New("CSRF key is empty")
	}
	nonce := make([]byte, csrfNonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	issued := make([]byte, csrfTimeLen)
	binary.BigEndian.PutUint64(issued, uint64(time.Now().Unix()))

	mac := hmac.New(sha256.New, m.key)
	mac.Write(nonce)
	mac.Write(issued)
	sig := mac.Sum(nil)

	raw := make([]byte, 0, csrfRawLen)
	raw = append(raw, nonce...)
	raw = append(raw, issued...)
	raw = append(raw, sig...)
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// ValidateToken checks the signature and expiry. The token is not consumed (safe to retry the same form).
func (m *CSRFManager) ValidateToken(token string) error {
	if token == "" {
		return errors.New("empty CSRF token")
	}
	if len(m.key) == 0 {
		return errors.New("CSRF key is empty")
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != csrfRawLen {
		return errors.New("invalid CSRF token")
	}

	nonce := raw[:csrfNonceLen]
	issuedBytes := raw[csrfNonceLen : csrfNonceLen+csrfTimeLen]
	gotMAC := raw[csrfNonceLen+csrfTimeLen:]

	mac := hmac.New(sha256.New, m.key)
	mac.Write(nonce)
	mac.Write(issuedBytes)
	expected := mac.Sum(nil)
	if subtle.ConstantTimeCompare(gotMAC, expected) != 1 {
		return errors.New("invalid CSRF token")
	}

	issued := time.Unix(int64(binary.BigEndian.Uint64(issuedBytes)), 0)
	now := time.Now()
	if issued.After(now.Add(5 * time.Minute)) {
		return errors.New("invalid CSRF token")
	}
	if now.Sub(issued) > csrfValidFor {
		return errors.New("expired CSRF token")
	}
	return nil
}

// GetTokenFromRequest extracts CSRF token from request
func GetTokenFromRequest(r *http.Request) string {
	if token := r.FormValue("csrf_token"); token != "" {
		return token
	}
	return r.Header.Get("X-CSRF-Token")
}

// CompareTokens performs constant-time comparison of CSRF tokens
func CompareTokens(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
