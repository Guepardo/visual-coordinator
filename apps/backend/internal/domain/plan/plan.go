package plan

import "fmt"

type Status string

const (
	Draft     Status = "draft"
	Active    Status = "active"
	Completed Status = "completed"
	Cancelled Status = "cancelled"
)

func (s Status) Valid() bool {
	return s == Draft || s == Active || s == Completed || s == Cancelled
}

func Transition(from, to Status) error {
	if !from.Valid() || !to.Valid() {
		return fmt.Errorf("invalid plan status transition %q -> %q", from, to)
	}
	if (from == Draft && (to == Active || to == Cancelled)) ||
		(from == Active && (to == Completed || to == Cancelled)) {
		return nil
	}
	return fmt.Errorf("invalid plan status transition %q -> %q", from, to)
}
