package assistant

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeModel struct {
	answers []Answer
	calls   int
}

func (m *fakeModel) Generate(_ context.Context, _ string, _ []Document) (Answer, error) {
	if m.calls >= len(m.answers) {
		return Answer{}, errors.New("no scripted answer")
	}
	a := m.answers[m.calls]
	m.calls++
	return a, nil
}

type fakeTool struct {
	name     string
	readOnly bool
}

func (t fakeTool) Name() string   { return t.name }
func (t fakeTool) ReadOnly() bool { return t.readOnly }
func (t fakeTool) Execute(_ context.Context, _ map[string]string) (string, error) {
	return "order is pending", nil
}

func gateway(t *testing.T, model Model, tools ...Tool) *Gateway {
	t.Helper()
	r := MemoryRetriever{Documents: []Document{{ID: "order-policy", Tenant: "shop-a", Text: "pending order payment support policy"}}}
	g, err := NewGateway(model, r, tools, 2, 3, 2, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestAskReturnsGroundedAnswer(t *testing.T) {
	m := &fakeModel{answers: []Answer{{Text: "The order may remain pending.", Citations: []string{"order-policy"}}}}
	a, err := gateway(t, m).Ask(context.Background(), "shop-a", "pending order")
	if err != nil {
		t.Fatal(err)
	}
	if a.Text == "" || len(a.Citations) != 1 {
		t.Fatalf("unexpected answer: %#v", a)
	}
}

func TestAskRejectsUnknownCitation(t *testing.T) {
	m := &fakeModel{answers: []Answer{{Text: "unsupported", Citations: []string{"other-tenant"}}}}
	if _, err := gateway(t, m).Ask(context.Background(), "shop-a", "pending order"); !errors.Is(err, ErrMissingCitation) {
		t.Fatalf("Ask error = %v, want missing citation", err)
	}
}

func TestAskRequiresApprovalForMutatingTool(t *testing.T) {
	m := &fakeModel{answers: []Answer{{Tool: &ToolCall{Name: "cancel-order"}}}}
	if _, err := gateway(t, m, fakeTool{name: "cancel-order"}).Ask(context.Background(), "shop-a", "cancel order"); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("Ask error = %v, want approval required", err)
	}
}

func TestAskAllowsBoundedReadOnlyTool(t *testing.T) {
	m := &fakeModel{answers: []Answer{
		{Tool: &ToolCall{Name: "order-status"}},
		{Text: "The order is pending.", Citations: []string{"tool:order-status"}},
	}}
	if _, err := gateway(t, m, fakeTool{name: "order-status", readOnly: true}).Ask(context.Background(), "shop-a", "order status"); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryRetrieverEnforcesTenantScope(t *testing.T) {
	r := MemoryRetriever{Documents: []Document{
		{ID: "a", Tenant: "shop-a", Text: "refund policy"},
		{ID: "b", Tenant: "shop-b", Text: "refund policy"},
	}}
	docs, err := r.Search(context.Background(), "shop-a", "refund", 10)
	if err != nil || len(docs) != 1 || docs[0].Tenant != "shop-a" {
		t.Fatalf("Search = %#v, %v", docs, err)
	}
}
