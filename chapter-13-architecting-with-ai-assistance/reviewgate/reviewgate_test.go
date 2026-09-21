package reviewgate

import (
	"strings"
	"testing"
)

func validCandidate() Candidate {
	return Candidate{
		Decision:     "retain human approval for payment-state architecture changes",
		Alternatives: []string{"manual review only", "AI-assisted review with evidence gates"},
		Claims: []Claim{{
			Text:       "the proposed timeout remains inside the checkout budget",
			Impact:     ImpactHigh,
			Evidence:   []string{"load-test-2026-09-21", "ADR-0006"},
			VerifiedBy: "payment technical lead",
		}},
		Tests:        []string{"go test -race ./...", "contract test"},
		Approver:     "architecture decision owner",
		ResidualRisk: "provider latency distribution may change",
	}
}

func TestValidate(t *testing.T) {
	if err := Validate(validCandidate()); err != nil {
		t.Fatalf("Validate(valid) returned %v", err)
	}

	unsupported := validCandidate()
	unsupported.Claims[0].Evidence = nil
	if err := Validate(unsupported); err == nil || !strings.Contains(err.Error(), "evidence") {
		t.Fatalf("Validate(unsupported) = %v, want evidence error", err)
	}

	unowned := validCandidate()
	unowned.Approver = ""
	if err := Validate(unowned); err == nil || !strings.Contains(err.Error(), "approver") {
		t.Fatalf("Validate(unowned) = %v, want approver error", err)
	}
}

func FuzzValidateNeverAcceptsMissingDecision(f *testing.F) {
	f.Add("candidate")
	f.Fuzz(func(t *testing.T, evidence string) {
		candidate := validCandidate()
		candidate.Decision = ""
		candidate.Claims[0].Evidence = []string{evidence}
		if err := Validate(candidate); err == nil {
			t.Fatal("candidate without a decision was accepted")
		}
	})
}
