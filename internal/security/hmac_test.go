package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

func signHex(secret, payload []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyHMACSHA256(t *testing.T) {
	secret := []byte("super-secret-key")
	payload := []byte(`{"id":"evt_123","type":"payment.succeeded"}`)
	validHex := signHex(secret, payload)

	tests := []struct {
		name    string
		header  string
		wantErr error
	}{
		{
			name:    "valid prefixed signature",
			header:  "sha256=" + validHex,
			wantErr: nil,
		},
		{
			name:    "valid raw hex signature",
			header:  validHex,
			wantErr: nil,
		},
		{
			name:    "missing signature",
			header:  "",
			wantErr: ErrMissingSignature,
		},
		{
			name:    "invalid hex",
			header:  "sha256=not-hex",
			wantErr: ErrInvalidSignature,
		},
		{
			name:    "wrong signature",
			header:  "sha256=" + signHex([]byte("other-secret"), payload),
			wantErr: ErrInvalidSignature,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := VerifyHMACSHA256(secret, payload, tc.header)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err %v, want %v", err, tc.wantErr)
			}
		})
	}
}
