package auth

import "testing"

func TestCSRFManager_roundTrip(t *testing.T) {
	t.Parallel()
	m := NewCSRFManager("test-key-at-least-32-bytes-long-please!!")
	tok, err := m.GenerateToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := m.ValidateToken(tok); err != nil {
		t.Fatal(err)
	}
	if err := m.ValidateToken(tok); err != nil {
		t.Fatalf("second validation should succeed (token not one-time): %v", err)
	}
}

func TestCSRFManager_wrongKey(t *testing.T) {
	t.Parallel()
	a := NewCSRFManager("key-one___________________________")
	b := NewCSRFManager("key-two___________________________")
	tok, err := a.GenerateToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateToken(tok); err == nil {
		t.Fatal("expected invalid with different key")
	}
}
