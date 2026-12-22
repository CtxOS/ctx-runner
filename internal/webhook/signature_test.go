package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestValidSignature(t *testing.T) {
	secret := "test-secret"
	body := []byte(`{"action":"queued"}`)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !ValidSignature(secret, body, sig) {
		t.Fatal("expected signature to be valid")
	}
	if ValidSignature(secret, body, "sha256=00") {
		t.Fatal("expected malformed signature to be rejected")
	}
	if ValidSignature(secret, []byte("modified"), sig) {
		t.Fatal("expected modified body to be rejected")
	}
}
