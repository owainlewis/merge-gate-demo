package auth

import (
	"errors"
	"testing"
	"time"
)

func TestParseBearer(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		want    string
		wantErr error
	}{
		{name: "standard Bearer", header: "Bearer abc123", want: "abc123"},
		{name: "lowercase bearer", header: "bearer abc123", want: "abc123"},
		{name: "uppercase BEARER", header: "BEARER abc123", want: "abc123"},
		{name: "mixed case BeArEr", header: "BeArEr abc123", want: "abc123"},
		{name: "extra whitespace around token", header: "bearer   abc123  ", want: "abc123"},
		{name: "token case preserved", header: "bearer AbC123xYz", want: "AbC123xYz"},
		{name: "different scheme", header: "Basic xyz", wantErr: ErrMalformedHeader},
		{name: "empty header", header: "", wantErr: ErrMalformedHeader},
		{name: "scheme only", header: "Bearer", wantErr: ErrMalformedHeader},
		{name: "missing space separator", header: "Bearerabc123", wantErr: ErrMalformedHeader},
		{name: "empty token after space", header: "bearer ", wantErr: ErrMalformedHeader},
		{name: "whitespace-only token", header: "BEARER   ", wantErr: ErrMalformedHeader},
		{name: "leading whitespace", header: " Bearer abc123", wantErr: ErrMalformedHeader},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseBearer(tc.header)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ParseBearer(%q) error = %v, want %v", tc.header, err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("ParseBearer(%q) = %q, %v; want %q, nil", tc.header, got, err, tc.want)
			}
		})
	}
}

func TestSignAndVerifyToken(t *testing.T) {
	secret := []byte("demo-signing-secret")
	now := time.Unix(1_700_000_000, 0)
	token := SignToken(secret, "user_42", now.Add(time.Hour))

	subject, err := VerifyToken(secret, token, now)
	if err != nil || subject != "user_42" {
		t.Fatalf("VerifyToken = %q, %v", subject, err)
	}
	if _, err := VerifyToken(secret, token, now.Add(2*time.Hour)); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("expected ErrExpiredToken, got %v", err)
	}
	if _, err := VerifyToken([]byte("wrong"), token, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}
