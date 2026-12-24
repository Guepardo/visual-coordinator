package plan

import (
	"errors"
	"fmt"
)

var (
	ErrDocumentNotEditable      = errors.New("document is not editable")
	ErrDocumentEmpty            = errors.New("document is empty")
	ErrAlreadyInReview          = errors.New("document is already in review")
	ErrFeedbackOpen             = errors.New("document has open feedback")
	ErrCannotApprove            = errors.New("document cannot be approved")
	ErrCannotCreateTasks        = errors.New("tasks require an approved document on an active plan")
	ErrFeedbackAlreadyAddressed = errors.New("feedback is already addressed")
)

// DeriveReviewState derives the review cycle from persisted document revisions
// and the current plan status. Missing revisions are represented by nil.
func DeriveReviewState(status Status, revision int, submittedRevision, approvedRevision *int) ReviewState {
	if revision <= 0 {
		return ReviewPlanning
	}
	if approvedRevision != nil && *approvedRevision == revision &&
		(status == Active || status == Completed) {
		return ReviewApproved
	}
	if submittedRevision != nil && *submittedRevision == revision {
		return ReviewInReview
	}
	return ReviewPlanning
}

// EnsureDocumentEditable allows document mutations only while the plan is draft
// and the document revision is in planning.
func EnsureDocumentEditable(status Status, state ReviewState) error {
	if status == Draft && state == ReviewPlanning {
		return nil
	}
	return fmt.Errorf("%w: plan status %q, review state %q", ErrDocumentNotEditable, status, state)
}

// EnsureCanSubmit enforces the gates for submitting the current revision.
func EnsureCanSubmit(status Status, document Document, openFeedback int) error {
	if status != Draft {
		return fmt.Errorf("%w: plan status is %q", ErrDocumentNotEditable, status)
	}
	if document.Revision < 1 || !document.HasContent() {
		return ErrDocumentEmpty
	}
	if document.ApprovedRevision != nil {
		return fmt.Errorf("%w: document is approved", ErrDocumentNotEditable)
	}
	if document.ReviewState(status) == ReviewInReview {
		return ErrAlreadyInReview
	}
	if openFeedback > 0 {
		return ErrFeedbackOpen
	}
	return nil
}

// EnsureCanApprove enforces the gates for human approval of the submitted revision.
func EnsureCanApprove(status Status, document Document, openFeedback int) error {
	if status != Draft {
		return fmt.Errorf("%w: plan status is %q", ErrCannotApprove, status)
	}
	if document.Revision < 1 || !document.HasContent() {
		return ErrDocumentEmpty
	}
	if document.ApprovedRevision != nil {
		return fmt.Errorf("%w: document is already approved", ErrCannotApprove)
	}
	if document.ReviewState(status) != ReviewInReview {
		return fmt.Errorf("%w: document revision is not submitted for review", ErrCannotApprove)
	}
	if openFeedback > 0 {
		return ErrFeedbackOpen
	}
	return nil
}

// EnsureCanCreateTasks requires an active plan whose document revision is approved.
func EnsureCanCreateTasks(status Status, revision int, approvedRevision *int) error {
	if status != Active {
		return fmt.Errorf("%w: plan status is %q", ErrCannotCreateTasks, status)
	}
	if revision < 1 || approvedRevision == nil || *approvedRevision != revision {
		return ErrCannotCreateTasks
	}
	return nil
}

// TransitionFeedback allows only the single open -> addressed transition.
// Resolving an already addressed item is an error, not an idempotent no-op.
func TransitionFeedback(from FeedbackStatus) (FeedbackStatus, error) {
	switch from {
	case FeedbackOpen:
		return FeedbackAddressed, nil
	case FeedbackAddressed:
		return from, ErrFeedbackAlreadyAddressed
	default:
		return from, fmt.Errorf("%w: %q", ErrInvalidFeedbackStatus, from)
	}
}
