package coordinator

import (
	"context"
	"testing"
)

func TestListFeedbackValidationAndFilters(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"items":[]}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.ListFeedback(ctx, "a1", "", true); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	if _, err := svc.ListFeedback(ctx, "a1", "p1", true); err != nil {
		t.Fatal(err)
	}
	if !g.openOnly || g.calls[0] != "ListFeedback:a1:p1" {
		t.Fatalf("openOnly=%v calls=%v", g.openOnly, g.calls)
	}
	if _, err := svc.ListFeedback(ctx, "a1", "p1", false); err != nil {
		t.Fatal(err)
	}
	if g.openOnly {
		t.Fatalf("expected openOnly false")
	}
}

func TestResolveFeedbackValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"id":"fb_1","status":"addressed"}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.ResolveFeedback(ctx, "a1", "", "done"); err == nil || err.Error() != "feedback id is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	out, err := svc.ResolveFeedback(ctx, "a1", "fb_1", "done")
	if err != nil || string(out) != `{"id":"fb_1","status":"addressed"}` {
		t.Fatalf("out=%s err=%v", out, err)
	}
	if g.note != "done" || g.calls[0] != "ResolveFeedback:a1:fb_1" {
		t.Fatalf("note=%q calls=%v", g.note, g.calls)
	}
}
