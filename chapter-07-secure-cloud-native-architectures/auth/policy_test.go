package auth

import (
	"errors"
	"testing"
	"time"
)

func TestPolicy(t *testing.T) {
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	p := Policy{Issuer: "https://id.example", Audience: "order-api", Clock: func() time.Time { return now }, Skew: time.Minute}
	valid := Claims{Issuer: p.Issuer, Subject: "c-1", Audience: []string{p.Audience}, Scopes: []string{"orders:read"}, ExpiresAt: now.Add(time.Hour)}
	tests := []struct {
		name   string
		claims Claims
		scope  string
		denied bool
	}{
		{"valid", valid, "orders:read", false},
		{"wrong issuer", func() Claims { c := valid; c.Issuer = "https://evil.example"; return c }(), "orders:read", true},
		{"wrong audience", func() Claims { c := valid; c.Audience = []string{"analytics"}; return c }(), "orders:read", true},
		{"expired", func() Claims { c := valid; c.ExpiresAt = now.Add(-2 * time.Minute); return c }(), "orders:read", true},
		{"missing scope", valid, "orders:write", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := p.Validate(tc.claims, tc.scope)
			if errors.Is(err, ErrDenied) != tc.denied {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestOrderOwnership(t *testing.T) {
	if err := AuthorizeOrderOwner("c-1", "c-1"); err != nil {
		t.Fatal(err)
	}
	if err := AuthorizeOrderOwner("c-1", "c-2"); !errors.Is(err, ErrDenied) {
		t.Fatalf("got %v", err)
	}
}

func TestInvalidPolicyFailsClosed(t *testing.T) {
	p := Policy{Issuer: "https://id.example", Audience: "order-api"}
	if err := p.Validate(Claims{}, "orders:read"); !errors.Is(err, ErrInvalidPolicy) {
		t.Fatalf("got %v, want ErrInvalidPolicy", err)
	}
}
