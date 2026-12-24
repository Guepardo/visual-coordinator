package httpadapter

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	"github.com/visual-coordinator/backend/internal/infrastructure/events"
)

type trackedEventHub struct {
	hub *events.Hub
	mu  sync.Mutex
	sub int
	un  int
	chg chan struct{}
}

func newTrackedEventHub() *trackedEventHub {
	return &trackedEventHub{hub: events.NewHub(), chg: make(chan struct{}, 32)}
}

func (t *trackedEventHub) Subscribe(planID string) <-chan int {
	stream := t.hub.Subscribe(planID)
	t.mu.Lock()
	t.sub++
	t.mu.Unlock()
	t.chg <- struct{}{}
	return stream
}

func (t *trackedEventHub) Unsubscribe(planID string, stream <-chan int) {
	t.hub.Unsubscribe(planID, stream)
	t.mu.Lock()
	t.un++
	t.mu.Unlock()
	t.chg <- struct{}{}
}

func (t *trackedEventHub) counts() (int, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.sub, t.un
}

func (h *trackedEventHub) waitFor(t *testing.T, subscribed, unsubscribed int) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		sub, un := h.counts()
		if sub == subscribed && un == unsubscribed {
			return
		}
		select {
		case <-h.chg:
		case <-deadline:
			t.Fatalf("timed out waiting for subscribers=%d unsubscribed=%d, got %d/%d", subscribed, unsubscribed, sub, un)
		}
	}
}

func openSSE(t *testing.T, serverURL, planID string) (*http.Response, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, serverURL+"/api/plans/"+planID+"/document/events", nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	return resp, cancel
}

func readSSEEvent(t *testing.T, resp *http.Response) (string, string) {
	t.Helper()
	reader := bufio.NewReader(resp.Body)
	idLine, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read id line: %v", err)
	}
	dataLine, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read data line: %v", err)
	}
	blank, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read event separator: %v", err)
	}
	if strings.TrimSpace(blank) != "" {
		t.Fatalf("expected blank event separator, got %q", blank)
	}
	return strings.TrimRight(idLine, "\r\n"), strings.TrimRight(dataLine, "\r\n")
}

func TestDocumentEventsStreamsRevisionAndUnsubscribesOnCancel(t *testing.T) {
	tracked := newTrackedEventHub()
	fake := &fakeService{}
	server := httptest.NewServer(NewServer(fake, tracked).Handler())
	defer server.Close()

	resp, cancel := openSSE(t, server.URL, "p1")
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "text/event-stream" ||
		resp.Header.Get("Cache-Control") != "no-cache" ||
		resp.Header.Get("Connection") != "keep-alive" {
		cancel()
		t.Fatalf("unexpected SSE headers: %v", resp.Header)
	}
	tracked.waitFor(t, 1, 0)
	tracked.hub.Publish("p1", 2)
	idLine, dataLine := readSSEEvent(t, resp)
	if idLine != "id: 2" || dataLine != `data: {"revision":2}` {
		cancel()
		t.Fatalf("unexpected SSE event: %q %q", idLine, dataLine)
	}
	var payload struct {
		Revision int `json:"revision"`
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(dataLine, "data: ")), &payload); err != nil || payload.Revision != 2 {
		cancel()
		t.Fatalf("invalid SSE revision payload: %q err=%v", dataLine, err)
	}
	cancel()
	_ = resp.Body.Close()
	tracked.waitFor(t, 1, 1)
}

func TestDocumentEventsMultipleSubscribers(t *testing.T) {
	tracked := newTrackedEventHub()
	server := httptest.NewServer(NewServer(&fakeService{}, tracked).Handler())
	defer server.Close()

	first, cancelFirst := openSSE(t, server.URL, "p1")
	second, cancelSecond := openSSE(t, server.URL, "p1")
	if first.StatusCode != http.StatusOK || second.StatusCode != http.StatusOK {
		cancelFirst()
		cancelSecond()
		t.Fatalf("expected streams, got %d and %d", first.StatusCode, second.StatusCode)
	}
	tracked.waitFor(t, 2, 0)
	tracked.hub.Publish("p1", 5)

	if id, data := readSSEEvent(t, first); id != "id: 5" || data != `data: {"revision":5}` {
		t.Fatalf("unexpected first stream event: %q %q", id, data)
	}
	if id, data := readSSEEvent(t, second); id != "id: 5" || data != `data: {"revision":5}` {
		t.Fatalf("unexpected second stream event: %q %q", id, data)
	}
	cancelFirst()
	cancelSecond()
	_ = first.Body.Close()
	_ = second.Body.Close()
	tracked.waitFor(t, 2, 2)
}

func TestDocumentEventsPlanNotFoundAndMethod(t *testing.T) {
	fake := &fakeService{errors: map[string]error{"GetDocument": planapp.ErrNotFound}}
	handler := NewServer(fake, newTrackedEventHub()).Handler()

	recorder := doRequest(handler, http.MethodGet, "/api/plans/missing/document/events", "", nil)
	if recorder.Code != http.StatusNotFound || recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected JSON 404, got %d %s", recorder.Code, recorder.Header().Get("Content-Type"))
	}
	assertErrorBody(t, recorder, "not_found")

	noCallFake := &fakeService{}
	recorder = doRequest(NewServer(noCallFake, newTrackedEventHub()).Handler(), http.MethodPost, "/api/plans/p1/document/events", "", nil)
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") != "GET" {
		t.Fatalf("expected 405 GET, got %d allow=%q", recorder.Code, recorder.Header().Get("Allow"))
	}
	if len(noCallFake.calls) != 0 {
		t.Fatalf("method rejection must not call service: %v", noCallFake.calls)
	}
}

func TestDocumentEventsWithoutSubscriberReturnsUnavailable(t *testing.T) {
	recorder := doRequest(NewServer(&fakeService{}).Handler(), http.MethodGet, "/api/plans/p1/document/events", "", nil)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", recorder.Code, recorder.Body.String())
	}
	assertErrorBody(t, recorder, "internal_error")
}

func TestDocumentEventsClosesWhenHubCloses(t *testing.T) {
	tracked := newTrackedEventHub()
	server := httptest.NewServer(NewServer(&fakeService{}, tracked).Handler())
	defer server.Close()

	resp, cancel := openSSE(t, server.URL, "p1")
	defer cancel()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	tracked.waitFor(t, 1, 0)
	tracked.hub.Close()
	tracked.waitFor(t, 1, 1)
	buffer := make([]byte, 16)
	if read, _ := resp.Body.Read(buffer); read != 0 {
		t.Fatalf("expected closed stream, got %d bytes", read)
	}
}

type manualSubscriber struct {
	stream       chan int
	subscribed   chan string
	unsubscribed chan (<-chan int)
}

func (m *manualSubscriber) Subscribe(planID string) <-chan int {
	m.subscribed <- planID
	return m.stream
}

func (m *manualSubscriber) Unsubscribe(_ string, stream <-chan int) {
	m.unsubscribed <- stream
}

type failingFlusherWriter struct {
	header http.Header
	status int
}

func (w *failingFlusherWriter) Header() http.Header       { return w.header }
func (w *failingFlusherWriter) WriteHeader(status int)    { w.status = status }
func (w *failingFlusherWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func (w *failingFlusherWriter) Flush()                    {}

type nonFlushingWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *nonFlushingWriter) Header() http.Header         { return w.header }
func (w *nonFlushingWriter) WriteHeader(status int)      { w.status = status }
func (w *nonFlushingWriter) Write(p []byte) (int, error) { return w.body.Write(p) }

func TestDocumentEventsWriteAndFlushFailures(t *testing.T) {
	t.Run("non flushing writer", func(t *testing.T) {
		subscriber := &manualSubscriber{stream: make(chan int), subscribed: make(chan string, 1), unsubscribed: make(chan (<-chan int), 1)}
		handler := NewServer(&fakeService{}, subscriber).Handler()
		writer := &nonFlushingWriter{header: make(http.Header)}
		request := httptest.NewRequest(http.MethodGet, "/api/plans/p1/document/events", nil)
		handler.ServeHTTP(writer, request)
		if writer.status != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d: %s", writer.status, writer.body.String())
		}
		if !strings.Contains(writer.body.String(), `"code":"internal_error"`) {
			t.Fatalf("unexpected body: %s", writer.body.String())
		}
	})

	t.Run("write error stops stream", func(t *testing.T) {
		subscriber := &manualSubscriber{stream: make(chan int, 1), subscribed: make(chan string, 1), unsubscribed: make(chan (<-chan int), 1)}
		handler := NewServer(&fakeService{}, subscriber).Handler()
		writer := &failingFlusherWriter{header: make(http.Header)}
		request := httptest.NewRequest(http.MethodGet, "/api/plans/p1/document/events", nil)
		done := make(chan struct{})
		go func() {
			handler.ServeHTTP(writer, request)
			close(done)
		}()
		select {
		case planID := <-subscriber.subscribed:
			if planID != "p1" {
				t.Fatalf("unexpected subscribe plan: %q", planID)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for subscribe")
		}
		subscriber.stream <- 3
		select {
		case stream := <-subscriber.unsubscribed:
			if stream != subscriber.stream {
				t.Fatal("unexpected stream channel")
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for unsubscribe")
		}
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("handler did not return after write failure")
		}
	})
}
