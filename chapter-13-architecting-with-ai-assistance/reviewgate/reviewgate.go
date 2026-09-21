// Package reviewgate validates evidence and accountability metadata for an
// AI-assisted architecture candidate. It cannot decide whether the architecture
// is correct; that judgment remains with authorized human reviewers.
package reviewgate

import (
	"errors"
	"fmt"
	"strings"
)

// Impact expresses how badly an unsupported claim could distort a decision.
type Impact string

const (
	ImpactLow  Impact = "low"
	ImpactHigh Impact = "high"
)

// Claim records a model- or human-proposed statement and its verification state.
type Claim struct {
	Text       string
	Impact     Impact
	Evidence   []string
	VerifiedBy string
}

// Candidate is the reviewable unit produced by an assisted workflow.
type Candidate struct {
	Decision     string
	Alternatives []string
	Claims       []Claim
	Tests        []string
	Approver     string
	ResidualRisk string
}

// Validate checks whether the candidate is ready for accountable human review.
func Validate(c Candidate) error {
	if strings.TrimSpace(c.Decision) == "" {
		return errors.New("decision is required")
	}
	if len(c.Alternatives) < 2 {
		return errors.New("at least two alternatives are required")
	}
	if len(c.Tests) == 0 {
		return errors.New("at least one deterministic validation is required")
	}
	for i, claim := range c.Claims {
		if strings.TrimSpace(claim.Text) == "" {
			return fmt.Errorf("claim %d has no text", i)
		}
		if len(claim.Evidence) == 0 {
			return fmt.Errorf("claim %d has no evidence", i)
		}
		if claim.Impact == ImpactHigh && strings.TrimSpace(claim.VerifiedBy) == "" {
			return fmt.Errorf("high-impact claim %d requires a verifier", i)
		}
	}
	if strings.TrimSpace(c.Approver) == "" {
		return errors.New("accountable human approver is required")
	}
	if strings.TrimSpace(c.ResidualRisk) == "" {
		return errors.New("residual risk must be stated")
	}
	return nil
}
