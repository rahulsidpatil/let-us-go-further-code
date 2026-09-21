// Package docset validates structural properties of an architecture
// documentation index. It cannot establish semantic or production accuracy.
package docset

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Status identifies the lifecycle state of a documentation artifact.
type Status string

const (
	StatusDraft      Status = "draft"
	StatusProposed   Status = "proposed"
	StatusAccepted   Status = "accepted"
	StatusCurrent    Status = "current"
	StatusSuperseded Status = "superseded"
	StatusDeprecated Status = "deprecated"
)

// Artifact is one entry in the architecture documentation index.
type Artifact struct {
	ID         string
	Title      string
	Owner      string
	Audience   []string
	Status     Status
	Authority  string
	Links      []string
	VerifiedAt time.Time
}

// ADR contains the structural fields expected from an architecture decision
// record. Content quality still requires human review.
type ADR struct {
	ID           string
	Title        string
	Status       Status
	Owners       []string
	Context      string
	Decision     string
	Alternatives []string
	Consequences []string
	Validation   []string
	SupersededBy string
}

// ValidateADR reports missing or contradictory structural fields.
func ValidateADR(adr ADR) error {
	if strings.TrimSpace(adr.ID) == "" || strings.TrimSpace(adr.Title) == "" {
		return errors.New("ADR requires an identifier and title")
	}
	if len(adr.Owners) == 0 {
		return errors.New("ADR requires at least one owner")
	}
	if strings.TrimSpace(adr.Context) == "" || strings.TrimSpace(adr.Decision) == "" {
		return errors.New("ADR requires context and decision")
	}
	if len(adr.Consequences) == 0 || len(adr.Validation) == 0 {
		return errors.New("ADR requires consequences and validation or revisit triggers")
	}
	if adr.Status == StatusSuperseded && strings.TrimSpace(adr.SupersededBy) == "" {
		return errors.New("superseded ADR requires a replacement identifier")
	}
	return nil
}

// ValidateIndex checks identity, ownership, authority, and links. Links use
// artifact identifiers so that storage location can change independently.
func ValidateIndex(artifacts []Artifact) error {
	known := make(map[string]struct{}, len(artifacts))
	for _, artifact := range artifacts {
		if strings.TrimSpace(artifact.ID) == "" {
			return errors.New("artifact requires an identifier")
		}
		if _, exists := known[artifact.ID]; exists {
			return fmt.Errorf("duplicate artifact identifier %q", artifact.ID)
		}
		known[artifact.ID] = struct{}{}
		if strings.TrimSpace(artifact.Title) == "" || strings.TrimSpace(artifact.Owner) == "" {
			return fmt.Errorf("artifact %q requires title and owner", artifact.ID)
		}
		if len(artifact.Audience) == 0 {
			return fmt.Errorf("artifact %q requires an audience", artifact.ID)
		}
		if artifact.Status == StatusCurrent && strings.TrimSpace(artifact.Authority) == "" {
			return fmt.Errorf("current artifact %q requires an authority", artifact.ID)
		}
	}

	for _, artifact := range artifacts {
		for _, link := range artifact.Links {
			if _, exists := known[link]; !exists {
				return fmt.Errorf("artifact %q links to unknown artifact %q", artifact.ID, link)
			}
		}
	}
	return nil
}
