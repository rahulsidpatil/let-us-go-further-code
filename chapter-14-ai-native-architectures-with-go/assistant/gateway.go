// Package assistant provides a provider-neutral, bounded orchestration example
// for an AI-enabled support endpoint.
package assistant

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var (
	ErrBusy             = errors.New("assistant concurrency limit reached")
	ErrMissingCitation  = errors.New("answer has no valid citation")
	ErrToolNotAllowed   = errors.New("tool is not allowed")
	ErrApprovalRequired = errors.New("tool requires human approval")
)

type Document struct {
	ID, Tenant, Text string
}

type Answer struct {
	Text      string
	Citations []string
	Tool      *ToolCall
}

type ToolCall struct {
	Name      string
	Arguments map[string]string
}

type Model interface {
	Generate(context.Context, string, []Document) (Answer, error)
}

type Retriever interface {
	Search(context.Context, string, string, int) ([]Document, error)
}

type Tool interface {
	Name() string
	ReadOnly() bool
	Execute(context.Context, map[string]string) (string, error)
}

type Gateway struct {
	model     Model
	retriever Retriever
	tools     map[string]Tool
	sem       chan struct{}
	timeout   time.Duration
	maxDocs   int
	maxSteps  int
}

func NewGateway(model Model, retriever Retriever, tools []Tool, concurrency, maxDocs, maxSteps int, timeout time.Duration) (*Gateway, error) {
	if model == nil || retriever == nil || concurrency < 1 || maxDocs < 1 || maxSteps < 1 || timeout <= 0 {
		return nil, errors.New("invalid gateway configuration")
	}
	registry := make(map[string]Tool, len(tools))
	for _, tool := range tools {
		if tool == nil || strings.TrimSpace(tool.Name()) == "" {
			return nil, errors.New("tool requires a name")
		}
		if _, exists := registry[tool.Name()]; exists {
			return nil, fmt.Errorf("duplicate tool %q", tool.Name())
		}
		registry[tool.Name()] = tool
	}
	return &Gateway{model: model, retriever: retriever, tools: registry, sem: make(chan struct{}, concurrency), timeout: timeout, maxDocs: maxDocs, maxSteps: maxSteps}, nil
}

func (g *Gateway) Ask(ctx context.Context, tenant, question string) (Answer, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(question) == "" {
		return Answer{}, errors.New("tenant and question are required")
	}
	select {
	case g.sem <- struct{}{}:
		defer func() { <-g.sem }()
	default:
		return Answer{}, ErrBusy
	}
	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	docs, err := g.retriever.Search(ctx, tenant, question, g.maxDocs)
	if err != nil {
		return Answer{}, fmt.Errorf("retrieve: %w", err)
	}
	allowed := make(map[string]struct{}, len(docs))
	for _, doc := range docs {
		if doc.Tenant != tenant {
			return Answer{}, errors.New("retriever returned a document outside tenant scope")
		}
		allowed[doc.ID] = struct{}{}
	}

	for step := 0; step < g.maxSteps; step++ {
		answer, err := g.model.Generate(ctx, question, docs)
		if err != nil {
			return Answer{}, fmt.Errorf("generate: %w", err)
		}
		if answer.Tool == nil {
			if err := validateCitations(answer.Citations, allowed); err != nil {
				return Answer{}, err
			}
			return answer, nil
		}
		tool, ok := g.tools[answer.Tool.Name]
		if !ok {
			return Answer{}, ErrToolNotAllowed
		}
		if !tool.ReadOnly() {
			return Answer{}, ErrApprovalRequired
		}
		result, err := tool.Execute(ctx, answer.Tool.Arguments)
		if err != nil {
			return Answer{}, fmt.Errorf("execute tool %q: %w", tool.Name(), err)
		}
		docs = append(docs, Document{ID: "tool:" + tool.Name(), Tenant: tenant, Text: result})
		allowed["tool:"+tool.Name()] = struct{}{}
	}
	return Answer{}, errors.New("model exceeded step budget")
}

func validateCitations(citations []string, allowed map[string]struct{}) error {
	if len(citations) == 0 {
		return ErrMissingCitation
	}
	for _, citation := range citations {
		if _, ok := allowed[citation]; !ok {
			return fmt.Errorf("%w: %s", ErrMissingCitation, citation)
		}
	}
	return nil
}

type MemoryRetriever struct{ Documents []Document }

func (r MemoryRetriever) Search(_ context.Context, tenant, query string, limit int) ([]Document, error) {
	terms := strings.Fields(strings.ToLower(query))
	type ranked struct {
		doc   Document
		score int
	}
	var matches []ranked
	for _, doc := range r.Documents {
		if doc.Tenant != tenant {
			continue
		}
		body := strings.ToLower(doc.Text)
		score := 0
		for _, term := range terms {
			if strings.Contains(body, term) {
				score++
			}
		}
		if score > 0 {
			matches = append(matches, ranked{doc, score})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	if len(matches) > limit {
		matches = matches[:limit]
	}
	result := make([]Document, len(matches))
	for i := range matches {
		result[i] = matches[i].doc
	}
	return result, nil
}
