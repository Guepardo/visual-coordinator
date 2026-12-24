package httpadapter

import "net/http"

// DocumentEventSubscriber is the consumer-side port for the in-memory document
// revision hub. Subscribe returns a channel of committed revisions and
// Unsubscribe releases it when the client disconnects or the stream ends.
type DocumentEventSubscriber interface {
	Subscribe(planID string) <-chan int
	Unsubscribe(planID string, stream <-chan int)
}

type Server struct {
	service Service
	events  DocumentEventSubscriber
}

// NewServer composes the HTTP adapter. An optional document event subscriber
// may be injected; when omitted, existing routes keep working and the SSE
// endpoint reports that event streaming is unavailable.
func NewServer(service Service, subscribers ...DocumentEventSubscriber) *Server {
	server := &Server{service: service}
	if len(subscribers) > 0 {
		server.events = subscribers[0]
	}
	return server
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/plans", s.handlePlans)
	mux.HandleFunc("/api/plans/", s.handlePlanRoute)
	mux.HandleFunc("/api/cli/plans", s.handleCLIPlans)
	mux.HandleFunc("/api/cli/plans/", s.handleCLIPlanRoute)
	mux.HandleFunc("/api/cli/tasks/", s.handleCLITaskRoute)
	mux.HandleFunc("/api/cli/feedback/", s.handleCLIFeedbackRoute)
	mux.HandleFunc("/", handleNotFound)
	return withJSONHeaders(mux)
}

func withJSONHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Agent-Id")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeErrorStatus(w, http.StatusNotFound, "not_found", "route not found")
}
