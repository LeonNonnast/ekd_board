package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// WriteTimeout bounds network I/O while auth fences an emission against logout.
// A slow socket loses its stream instead of blocking global auth for seconds.
const WriteTimeout = 100 * time.Millisecond

type Resolve func(*http.Request, string) (Grant, error)

// Middleware must run inside the session guard. Only the exact contract routes
// are intercepted; all other methods/paths retain their normal API semantics.
func (s *Service) Middleware(resolve Resolve) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) != 5 || parts[0] != "v1" || parts[1] != "installations" || parts[3] != "live" || (parts[4] != "events" || r.Method != "GET") && (parts[4] != "refresh" || r.Method != "POST") {
				next.ServeHTTP(w, r)
				return
			}
			g, err := resolve(r, parts[2])
			if err != nil {
				w.WriteHeader(503)
				return
			}
			if parts[4] == "refresh" {
				s.refresh(w, r, g)
				return
			}
			s.serve(w, r, g)
		})
	}
}
func (s *Service) serve(w http.ResponseWriter, r *http.Request, g Grant) {
	sub, err := s.subscribe(g)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer s.unsubscribe(sub)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(w)
	var id uint64
	started := false
	emit := func(e Event) error {
		id++
		e.StreamID = strconv.FormatUint(id, 10)
		// Each receiver has its own internal ID (isolated LIVE never gets another
		// session's opaque identifier), even though power observations are coalesced.
		if e.Snapshot != nil {
			v := *e.Snapshot
			v.InstallationID = g.Installation
			e.Snapshot = &v
		}
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if err := controller.SetWriteDeadline(time.Now().Add(WriteTimeout)); err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "event: %s\nid: %s\ndata: %s\n\n", e.Type, e.StreamID, b); err != nil {
			return err
		}
		return controller.Flush()
	}
	// Clear the finite server deadline; each individual write has its own bound.
	_ = controller.SetWriteDeadline(time.Time{})
	streamctx, streamcancel := context.WithCancel(r.Context())
	stopCancel := context.AfterFunc(sub.ctx, streamcancel)
	defer stopCancel()
	defer streamcancel()
	terminate := func(cause error) {
		select {
		case <-sub.done:
			if sub.reason != revoked {
				return
			}
			// Auth hooks also signal scope changes that retain this installation.
			// Recheck without the canceled stream context; a valid grant just closes.
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			cause = g.Check(ctx, func() error { return nil })
			cancel()
			if cause == nil {
				cause = sub.failure
			}
		default:
		}
		if cause != nil {
			s.end(emit, cause)
		}
	}
	heartbeat := time.NewTicker(Heartbeat)
	defer heartbeat.Stop()
	for {
		var e Event
		select {
		case <-r.Context().Done():
			return
		case <-sub.done:
			terminate(nil)
			return
		case e = <-sub.events:
		case <-heartbeat.C:
			if !started {
				continue
			}
			s.mu.Lock()
			e = s.status(sub.group)
			s.mu.Unlock()
			ctx, cancel := context.WithTimeout(streamctx, 25*time.Second)
			err = g.Check(ctx, func() error {
				if e.Type == "status" && e.Status != "stale" {
					s.mu.Lock()
					old := !sub.group.data.FetchedAt.IsZero() && time.Since(sub.group.data.FetchedAt) > 15*time.Minute
					s.mu.Unlock()
					if old {
						now := time.Now().UTC()
						if err := emit(Event{Type: "status", Status: "stale", At: &now}); err != nil {
							return err
						}
					}
				}
				return emit(e)
			})
			cancel()
			if err != nil {
				terminate(err)
				return
			}
			now := time.Now().UTC()
			e = Event{Type: "heartbeat", At: &now}
		}
		if e.Type == "snapshot" {
			started = true
		}
		ctx, cancel := context.WithTimeout(streamctx, 25*time.Second)
		err = g.Check(ctx, func() error { return emit(e) })
		cancel()
		if err != nil {
			terminate(err)
			return
		}
	}
}
func (s *Service) end(emit func(Event) error, err error) {
	status := "provider_unavailable"
	var retry *time.Time
	var access *AccessError
	if errors.As(err, &access) {
		status, retry = access.Status, access.RetryAt
	}
	now := time.Now().UTC()
	_ = emit(Event{Type: "status", Status: status, At: &now, RetryAt: retry})
}

type AccessError struct {
	Status  string
	RetryAt *time.Time
}

func (e *AccessError) Error() string { return "live: " + e.Status }
func (s *Service) refresh(w http.ResponseWriter, r *http.Request, g Grant) {
	sub, err := s.subscribe(g)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer s.unsubscribe(sub)
	reply := make(chan Event, 1)
	select {
	case sub.group.refresh <- reply:
	case <-r.Context().Done():
		return
	case <-sub.done:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	var e Event
	select {
	case e = <-reply:
	case <-r.Context().Done():
		return
	case <-sub.done:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	s.mu.Lock()
	if e.Status == "fresh" {
		v := snapshot(g.Installation, sub.group.data)
		e = Event{Type: "snapshot", Snapshot: &v}
	}
	s.mu.Unlock()
	e.StreamID = "1"
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(e)
}

// MarshalJSON preserves the discriminated contract, including explicit null
// retryAt for statuses without a scheduled retry.
func (e Event) MarshalJSON() ([]byte, error) {
	v := map[string]any{"type": e.Type, "streamId": e.StreamID}
	switch e.Type {
	case "snapshot", "update":
		if e.Snapshot != nil {
			v["installationId"] = e.InstallationID
			v["timezone"] = e.Timezone
			v["readings"] = e.Readings
			v["fetchedAt"] = e.FetchedAt
			v["availableChannels"] = e.AvailableChannels
			v["flow"] = e.Flow
		}
	case "status":
		v["status"] = e.Status
		v["at"] = e.At
		v["retryAt"] = e.RetryAt
	case "heartbeat":
		v["at"] = e.At
	}
	return json.Marshal(v)
}
