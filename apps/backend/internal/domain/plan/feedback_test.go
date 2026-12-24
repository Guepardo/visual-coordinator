package plan

import (
	"errors"
	"testing"
)

func TestFeedbackStatusValid(t *testing.T) {
	for _, status := range []FeedbackStatus{FeedbackOpen, FeedbackAddressed} {
		if !status.Valid() {
			t.Fatalf("expected %q to be valid", status)
		}
	}
	for _, status := range []FeedbackStatus{"", "resolved"} {
		if status.Valid() {
			t.Fatalf("expected %q to be invalid", status)
		}
	}
}

func TestFeedbackValidate(t *testing.T) {
	valid := Feedback{Comment: "ajustar", Status: FeedbackOpen}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid feedback rejected: %v", err)
	}
	if err := (Feedback{Status: FeedbackOpen}).Validate(); !errors.Is(err, ErrEmptyFeedbackComment) {
		t.Fatalf("expected ErrEmptyFeedbackComment, got %v", err)
	}
	if err := (Feedback{Comment: "  \n\t", Status: FeedbackOpen}).Validate(); !errors.Is(err, ErrEmptyFeedbackComment) {
		t.Fatalf("expected ErrEmptyFeedbackComment for blank comment, got %v", err)
	}
	if err := (Feedback{Comment: "ok", Status: "resolved"}).Validate(); !errors.Is(err, ErrInvalidFeedbackStatus) {
		t.Fatalf("expected ErrInvalidFeedbackStatus, got %v", err)
	}
}

func TestFeedbackIsOpen(t *testing.T) {
	if !(Feedback{Status: FeedbackOpen}).IsOpen() {
		t.Fatal("open feedback should report IsOpen")
	}
	if (Feedback{Status: FeedbackAddressed}).IsOpen() {
		t.Fatal("addressed feedback should not report IsOpen")
	}
}

func TestFeedbackMarkAddressed(t *testing.T) {
	feedback := Feedback{Status: FeedbackOpen}
	if err := feedback.MarkAddressed("agent-1", "corrigido"); err != nil {
		t.Fatalf("MarkAddressed: %v", err)
	}
	if feedback.Status != FeedbackAddressed || feedback.AddressedBy != "agent-1" || feedback.ResolutionNote != "corrigido" {
		t.Fatalf("unexpected feedback after transition: %#v", feedback)
	}

	// The domain decision is that a second resolution is an error, not idempotent.
	if err := feedback.MarkAddressed("agent-2", "de novo"); !errors.Is(err, ErrFeedbackAlreadyAddressed) {
		t.Fatalf("expected ErrFeedbackAlreadyAddressed, got %v", err)
	}
	if feedback.AddressedBy != "agent-1" || feedback.ResolutionNote != "corrigido" {
		t.Fatalf("failed transition must not change feedback: %#v", feedback)
	}

	invalid := Feedback{Status: "resolved"}
	if err := invalid.MarkAddressed("agent-1", ""); !errors.Is(err, ErrInvalidFeedbackStatus) {
		t.Fatalf("expected ErrInvalidFeedbackStatus, got %v", err)
	}
}
