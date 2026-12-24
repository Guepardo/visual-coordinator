package plan

import (
	"errors"
	"fmt"
	"strings"
)

type FeedbackStatus string

const (
	FeedbackOpen      FeedbackStatus = "open"
	FeedbackAddressed FeedbackStatus = "addressed"
)

func (s FeedbackStatus) Valid() bool {
	return s == FeedbackOpen || s == FeedbackAddressed
}

type Feedback struct {
	ID             string
	PlanID         string
	BatchID        string
	Revision       int
	SectionID      string
	SectionHeading string
	Excerpt        string
	Comment        string
	Status         FeedbackStatus
	ResolutionNote string
	AddressedBy    string
}

var (
	ErrEmptyFeedbackComment  = errors.New("feedback comment is required")
	ErrInvalidFeedbackStatus = errors.New("invalid feedback status")
)

func (f Feedback) IsOpen() bool {
	return f.Status == FeedbackOpen
}

// Validate enforces the invariants required to record a feedback item.
func (f Feedback) Validate() error {
	if strings.TrimSpace(f.Comment) == "" {
		return ErrEmptyFeedbackComment
	}
	if !f.Status.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidFeedbackStatus, f.Status)
	}
	return nil
}

// MarkAddressed transitions an open feedback item to addressed exactly once.
func (f *Feedback) MarkAddressed(actor, note string) error {
	next, err := TransitionFeedback(f.Status)
	if err != nil {
		return err
	}
	f.Status = next
	f.AddressedBy = actor
	f.ResolutionNote = note
	return nil
}
