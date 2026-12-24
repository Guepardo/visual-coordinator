package httpadapter

import (
	"fmt"
	"net/http"
)

// handleDocumentEvents streams committed document revisions as Server-Sent
// Events. The stream intentionally does not send an initial snapshot: after
// (re)connecting the client fetches GET /api/plans/:planId/document, then only
// invalidates/reloads when a new revision event arrives. Each successful
// document mutation or approval publishes exactly one event after commit.
func (s *Server) handleDocumentEvents(w http.ResponseWriter, r *http.Request, planID string) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	if _, err := s.service.GetDocument(r.Context(), planID); err != nil {
		writeError(w, err)
		return
	}
	if s.events == nil {
		writeErrorStatus(w, http.StatusServiceUnavailable, "internal_error", "document events are not configured")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErrorStatus(w, http.StatusInternalServerError, "internal_error", "streaming is not supported")
		return
	}

	stream := s.events.Subscribe(planID)
	defer s.events.Unsubscribe(planID, stream)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case revision, open := <-stream:
			if !open {
				return
			}
			if _, err := fmt.Fprintf(w, "id: %d\ndata: {\"revision\":%d}\n\n", revision, revision); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
