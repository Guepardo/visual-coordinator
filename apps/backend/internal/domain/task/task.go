package task

import "fmt"

type Status string

const (
	Pending        Status = "pending"
	Ready          Status = "ready"
	Running        Status = "running"
	NeedsAttention Status = "needs_attention"
	Completed      Status = "completed"
)

func (s Status) Valid() bool {
	return s == Pending || s == Ready || s == Running || s == NeedsAttention || s == Completed
}

func Transition(from, to Status) error {
	if !from.Valid() || !to.Valid() {
		return fmt.Errorf("invalid task status transition %q -> %q", from, to)
	}
	allowed := map[Status][]Status{
		Pending:        {Ready},
		Ready:          {Running},
		Running:        {Completed, NeedsAttention, Pending},
		NeedsAttention: {Running, Pending},
	}
	for _, candidate := range allowed[from] {
		if candidate == to {
			return nil
		}
	}
	return fmt.Errorf("invalid task status transition %q -> %q", from, to)
}
