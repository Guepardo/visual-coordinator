package coordinator

import (
	"context"
	"testing"
)

func intPtr(value int) *int          { return &value }
func stringPtr(value string) *string { return &value }

func TestGetDocumentValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"revision":0}`)}
	svc := New(g)
	if _, err := svc.GetDocument(context.Background(), "a1", ""); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	out, err := svc.GetDocument(context.Background(), "a1", "p1")
	if err != nil || string(out) != `{"revision":0}` {
		t.Fatalf("out=%s err=%v", out, err)
	}
	if len(g.calls) != 1 || g.calls[0] != "GetDocument:a1:p1" {
		t.Fatalf("calls=%v", g.calls)
	}
}

func TestReplaceDocumentValidationAndRevisionZero(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"revision":1}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.ReplaceDocument(ctx, "a1", "", intPtr(0), stringPtr("# T")); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.ReplaceDocument(ctx, "a1", "p1", nil, stringPtr("# T")); err == nil || err.Error() != "--if-revision is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.ReplaceDocument(ctx, "a1", "p1", intPtr(0), nil); err == nil || err.Error() != "--file is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	if _, err := svc.ReplaceDocument(ctx, "a1", "p1", intPtr(0), stringPtr("")); err != nil {
		t.Fatal(err)
	}
	if g.docInput.IfRevision != 0 || g.docInput.Markdown != "" || g.calls[0] != "ReplaceDocument:a1:p1" {
		t.Fatalf("input=%+v calls=%v", g.docInput, g.calls)
	}
	if _, err := svc.ReplaceDocument(ctx, "a1", "p1", intPtr(3), stringPtr("# T\n")); err != nil {
		t.Fatal(err)
	}
	if g.docInput.IfRevision != 3 || g.docInput.Markdown != "# T\n" {
		t.Fatalf("input=%+v", g.docInput)
	}
}

func TestAddSectionValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"revision":2,"section_id":"sec_1"}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.AddSection(ctx, "a1", "", intPtr(1), "H", 1, stringPtr("B"), ""); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AddSection(ctx, "a1", "p1", nil, "H", 1, stringPtr("B"), ""); err == nil || err.Error() != "--if-revision is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AddSection(ctx, "a1", "p1", intPtr(1), "", 1, stringPtr("B"), ""); err == nil || err.Error() != "--heading is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AddSection(ctx, "a1", "p1", intPtr(1), "H", 1, nil, ""); err == nil || err.Error() != "--file is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	if _, err := svc.AddSection(ctx, "a1", "p1", intPtr(1), "H", 2, stringPtr("B"), "sec_a"); err != nil {
		t.Fatal(err)
	}
	want := SectionInput{IfRevision: 1, Heading: "H", Level: 2, BodyMarkdown: "B", AfterSectionID: "sec_a"}
	if g.secInput != want || g.calls[0] != "AddSection:a1:p1" {
		t.Fatalf("input=%+v calls=%v", g.secInput, g.calls)
	}
}

func TestSetSectionValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"revision":2,"section_id":"sec_1"}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.SetSection(ctx, "a1", "", "s1", intPtr(1), nil, nil, stringPtr("B")); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.SetSection(ctx, "a1", "p1", "", intPtr(1), nil, nil, stringPtr("B")); err == nil || err.Error() != "section id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.SetSection(ctx, "a1", "p1", "s1", nil, nil, nil, stringPtr("B")); err == nil || err.Error() != "--if-revision is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.SetSection(ctx, "a1", "p1", "s1", intPtr(1), nil, nil, nil); err == nil || err.Error() != "--file is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	if _, err := svc.SetSection(ctx, "a1", "p1", "sec_1", intPtr(0), stringPtr("New"), intPtr(2), stringPtr("Body")); err != nil {
		t.Fatal(err)
	}
	if g.patch.IfRevision != 0 || g.patch.Heading == nil || *g.patch.Heading != "New" || g.patch.Level == nil || *g.patch.Level != 2 ||
		g.patch.BodyMarkdown == nil || *g.patch.BodyMarkdown != "Body" || g.patch.AppendMarkdown != nil {
		t.Fatalf("patch=%+v", g.patch)
	}
	if g.calls[0] != "UpdateSection:a1:p1:sec_1" {
		t.Fatalf("calls=%v", g.calls)
	}
}

func TestAppendSectionValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"revision":2,"section_id":"sec_1"}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.AppendSection(ctx, "a1", "", "s1", intPtr(1), stringPtr("B")); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AppendSection(ctx, "a1", "p1", "", intPtr(1), stringPtr("B")); err == nil || err.Error() != "section id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AppendSection(ctx, "a1", "p1", "s1", nil, stringPtr("B")); err == nil || err.Error() != "--if-revision is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AppendSection(ctx, "a1", "p1", "s1", intPtr(1), nil); err == nil || err.Error() != "--file is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	if _, err := svc.AppendSection(ctx, "a1", "p1", "sec_1", intPtr(4), stringPtr("More")); err != nil {
		t.Fatal(err)
	}
	if g.patch.IfRevision != 4 || g.patch.AppendMarkdown == nil || *g.patch.AppendMarkdown != "More" ||
		g.patch.BodyMarkdown != nil || g.patch.Heading != nil || g.patch.Level != nil {
		t.Fatalf("patch=%+v", g.patch)
	}
	if g.calls[0] != "UpdateSection:a1:p1:sec_1" {
		t.Fatalf("calls=%v", g.calls)
	}
}

func TestRemoveSectionValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"revision":3,"section_id":"sec_1"}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.RemoveSection(ctx, "a1", "", "s1", intPtr(1)); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.RemoveSection(ctx, "a1", "p1", "", intPtr(1)); err == nil || err.Error() != "section id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.RemoveSection(ctx, "a1", "p1", "s1", nil); err == nil || err.Error() != "--if-revision is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	if _, err := svc.RemoveSection(ctx, "a1", "p1", "sec_1", intPtr(0)); err != nil {
		t.Fatal(err)
	}
	if g.ifRev != 0 || g.calls[0] != "RemoveSection:a1:p1:sec_1" {
		t.Fatalf("ifRev=%d calls=%v", g.ifRev, g.calls)
	}
}

func TestSubmitPlanValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"revision":4}`)}
	svc := New(g)
	ctx := context.Background()
	if _, err := svc.SubmitPlan(ctx, "a1", "", intPtr(4)); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.SubmitPlan(ctx, "a1", "p1", nil); err == nil || err.Error() != "--if-revision is required" {
		t.Fatalf("err=%v", err)
	}
	if len(g.calls) != 0 {
		t.Fatalf("validation must not call gateway: %v", g.calls)
	}
	if _, err := svc.SubmitPlan(ctx, "a1", "p1", intPtr(4)); err != nil {
		t.Fatal(err)
	}
	if g.ifRev != 4 || g.calls[0] != "SubmitPlan:a1:p1" {
		t.Fatalf("ifRev=%d calls=%v", g.ifRev, g.calls)
	}
}
