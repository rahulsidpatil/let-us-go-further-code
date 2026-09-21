package auth

import (
	"errors"
	"slices"
	"time"
)

var ErrDenied = errors.New("access denied")
var ErrInvalidPolicy = errors.New("invalid policy configuration")

// Claims are passed here only after a maintained JWT/OIDC library has verified
// signature, algorithm, token type, and decoded claim types.
type Claims struct {
	Issuer, Subject      string
	Audience, Scopes     []string
	ExpiresAt, NotBefore time.Time
}

type Policy struct {
	Issuer, Audience string
	Clock            func() time.Time
	Skew             time.Duration
}

func (p Policy) Validate(c Claims, requiredScope string) error {
	if p.Issuer == "" || p.Audience == "" || p.Clock == nil || p.Skew < 0 {
		return ErrInvalidPolicy
	}
	now := p.Clock()
	if c.Issuer != p.Issuer || !slices.Contains(c.Audience, p.Audience) || c.Subject == "" {
		return ErrDenied
	}
	if !c.ExpiresAt.After(now.Add(-p.Skew)) || c.NotBefore.After(now.Add(p.Skew)) {
		return ErrDenied
	}
	if !slices.Contains(c.Scopes, requiredScope) {
		return ErrDenied
	}
	return nil
}

func AuthorizeOrderOwner(subject, orderCustomerID string) error {
	if subject == "" || subject != orderCustomerID {
		return ErrDenied
	}
	return nil
}
