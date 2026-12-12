package task

import "testing"

func TestTransition(t *testing.T) {
	for _, transition := range [][2]Status{{Pending, Ready}, {Ready, Running}, {Running, NeedsAttention}, {NeedsAttention, Pending}, {Running, Completed}} {
		if err := Transition(transition[0], transition[1]); err != nil {
			t.Fatalf("%s -> %s: %v", transition[0], transition[1], err)
		}
	}
	if err := Transition(Completed, Pending); err == nil {
		t.Fatal("expected completed task to remain terminal")
	}
}
