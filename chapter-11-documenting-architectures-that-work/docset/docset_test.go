package docset

import (
	"strings"
	"testing"
	"time"
)

func TestValidateADR(t *testing.T) {
	valid := ADR{
		ID:           "ADR-0008",
		Title:        "Maintain a navigable architecture documentation set",
		Status:       StatusAccepted,
		Owners:       []string{"architecture"},
		Context:      "Capstone decisions need a stable entry point.",
		Decision:     "Maintain a versioned documentation index.",
		Alternatives: []string{"single design document", "oral history"},
		Consequences: []string{"owners review affected artifacts with changes"},
		Validation:   []string{"onboarding navigation exercise"},
	}
	if err := ValidateADR(valid); err != nil {
		t.Fatalf("ValidateADR(valid) returned %v", err)
	}

	invalid := valid
	invalid.Validation = nil
	if err := ValidateADR(invalid); err == nil || !strings.Contains(err.Error(), "validation") {
		t.Fatalf("ValidateADR(invalid) = %v, want validation error", err)
	}

	superseded := valid
	superseded.Status = StatusSuperseded
	if err := ValidateADR(superseded); err == nil || !strings.Contains(err.Error(), "replacement") {
		t.Fatalf("ValidateADR(superseded) = %v, want replacement error", err)
	}
}

func TestValidateIndex(t *testing.T) {
	now := time.Date(2026, time.September, 20, 0, 0, 0, 0, time.UTC)
	valid := []Artifact{
		{
			ID: "context", Title: "System context", Owner: "architecture",
			Audience: []string{"engineering", "product"}, Status: StatusCurrent,
			Authority: "maintained architecture model", Links: []string{"payment-adr"},
			VerifiedAt: now,
		},
		{
			ID: "payment-adr", Title: "Payment resilience decision", Owner: "order-team",
			Audience: []string{"engineering", "operations"}, Status: StatusCurrent,
			Authority: "accepted ADR", VerifiedAt: now,
		},
	}
	if err := ValidateIndex(valid); err != nil {
		t.Fatalf("ValidateIndex(valid) returned %v", err)
	}

	unknown := append([]Artifact(nil), valid...)
	unknown[0].Links = []string{"missing"}
	if err := ValidateIndex(unknown); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("ValidateIndex(unknown) = %v, want unknown-link error", err)
	}

	duplicate := append(append([]Artifact(nil), valid...), valid[0])
	if err := ValidateIndex(duplicate); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("ValidateIndex(duplicate) = %v, want duplicate error", err)
	}
}
