package events

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestHubPublishSubscribeUnsubscribe(t *testing.T) {
	hub := NewHub()
	first := hub.Subscribe("p1")
	second := hub.Subscribe("p1")
	other := hub.Subscribe("p2")

	hub.Publish("p1", 1)
	hub.Publish("p1", 2)
	hub.Unsubscribe("p1", first)
	hub.Publish("p1", 3)

	if got := <-first; got != 1 {
		t.Fatalf("expected buffered revision 1 before close, got %d", got)
	}
	if got := <-first; got != 2 {
		t.Fatalf("expected buffered revision 2 before close, got %d", got)
	}
	if _, open := <-first; open {
		t.Fatal("expected first stream to be closed after unsubscribe")
	}
	if got := <-second; got != 1 {
		t.Fatalf("expected first revision 1, got %d", got)
	}
	if got := <-second; got != 2 {
		t.Fatalf("expected second revision 2, got %d", got)
	}
	if got := <-second; got != 3 {
		t.Fatalf("expected revision 3 after unrelated unsubscribe, got %d", got)
	}

	select {
	case got := <-other:
		t.Fatalf("p2 subscriber received p1 revision %d", got)
	default:
	}

	hub.Publish("p2", 9)
	if got := <-other; got != 9 {
		t.Fatalf("expected p2 revision 9, got %d", got)
	}

	hub.Unsubscribe("p1", first)
	hub.Unsubscribe("p1", nil)
	hub.Unsubscribe("missing", first)
	hub.Unsubscribe("p1", second)
	hub.Unsubscribe("p2", other)

	hub.mu.Lock()
	remaining := len(hub.subscribers)
	hub.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("expected empty subscriber map, got %d plans", remaining)
	}
}

func TestHubDoesNotBlockOnSlowSubscriber(t *testing.T) {
	hub := NewHub()
	slow := hub.Subscribe("p1")

	done := make(chan struct{})
	go func() {
		for revision := 0; revision < subscriberBuffer*3; revision++ {
			hub.Publish("p1", revision)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a slow subscriber")
	}
	if got := len(slow); got != subscriberBuffer {
		t.Fatalf("expected full buffer %d, got %d", subscriberBuffer, got)
	}
	for expected := 0; expected < subscriberBuffer; expected++ {
		if got := <-slow; got != expected {
			t.Fatalf("expected buffered revision %d, got %d", expected, got)
		}
	}
	hub.Unsubscribe("p1", slow)
}

func TestHubConcurrentPublishSubscribeUnsubscribe(t *testing.T) {
	hub := NewHub()
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for iteration := 0; iteration < 200; iteration++ {
				planID := fmt.Sprintf("p%d", (worker+iteration)%3)
				stream := hub.Subscribe(planID)
				hub.Publish(planID, iteration)
				select {
				case <-stream:
				default:
				}
				hub.Unsubscribe(planID, stream)
			}
		}(worker)
	}
	wg.Wait()

	hub.mu.Lock()
	remaining := len(hub.subscribers)
	hub.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("expected all subscribers cleaned up, got %d plans", remaining)
	}
}

func TestHubCloseClosesSubscribersAndRejectsNewSubscriptions(t *testing.T) {
	hub := NewHub()
	stream := hub.Subscribe("p1")
	hub.Close()
	hub.Close()

	if _, open := <-stream; open {
		t.Fatal("expected stream closed by Hub.Close")
	}
	closed := hub.Subscribe("p1")
	if _, open := <-closed; open {
		t.Fatal("expected Subscribe after Close to return a closed channel")
	}
	hub.Publish("p1", 1)
	hub.Unsubscribe("p1", stream)
}

func TestHubZeroValueWorks(t *testing.T) {
	var hub Hub
	stream := hub.Subscribe("p1")
	hub.Publish("p1", 4)
	if got := <-stream; got != 4 {
		t.Fatalf("expected revision 4, got %d", got)
	}
	hub.Unsubscribe("p1", stream)
	hub.Close()
}
