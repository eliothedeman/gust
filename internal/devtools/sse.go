package devtools

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	eventKindBuilding = "building"
	eventKindError    = "error"
	eventKindReload   = "reload"
)

// event is a message sent to the pages connected to the dev server.
type event struct {
	Kind    string `json:"kind"`
	Message string `json:"message,omitempty"`
}

// hub tracks the state of the build and forwards events to connected pages.
type hub struct {
	heartbeat time.Duration

	mu       sync.Mutex
	failed   string // message of the last build if it failed, until one succeeds
	building bool   // a build is in progress
	pages    map[chan event]struct{}
}

func newHub(heartbeat time.Duration) *hub {
	return &hub{heartbeat: heartbeat, pages: map[chan event]struct{}{}}
}

// subscribe registers a page. initial is the event describing the state the
// page joins in, or nil when the last build is good and none is running.
// cancel must be called when the page disconnects.
func (h *hub) subscribe() (events <-chan event, initial *event, cancel func()) {
	ch := make(chan event, 16)
	h.mu.Lock()
	h.pages[ch] = struct{}{}
	switch {
	case h.failed != "":
		initial = &event{Kind: eventKindError, Message: h.failed}
	case h.building:
		initial = &event{Kind: eventKindBuilding}
	}
	h.mu.Unlock()
	return ch, initial, func() {
		h.mu.Lock()
		delete(h.pages, ch)
		h.mu.Unlock()
	}
}

func (h *hub) buildStarted() {
	h.update(func() { h.building = true }, event{Kind: eventKindBuilding})
}

func (h *hub) buildFailed(message string) {
	h.update(func() { h.building, h.failed = false, message }, event{Kind: eventKindError, Message: message})
}

func (h *hub) buildSucceeded() {
	h.update(func() { h.building, h.failed = false, "" }, event{Kind: eventKindReload})
}

// assetsChanged asks the pages to reload for a change that needs no build.
// A previous build error stands: the binary being served is still stale.
func (h *hub) assetsChanged() {
	h.update(func() {}, event{Kind: eventKindReload})
}

func (h *hub) update(change func(), e event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	change()
	for ch := range h.pages {
		select {
		case ch <- e:
		default:
			// The page stopped reading. Drop it rather than block the build.
			delete(h.pages, ch)
			close(ch)
		}
	}
}

// serve streams events to a page until it disconnects. The server must not
// have a write timeout, which would cut the stream.
func (h *hub) serve(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "event stream needs a flushing response writer", http.StatusInternalServerError)
		return
	}
	events, initial, cancel := h.subscribe()
	defer cancel()

	w.Header().Set("Content-Type", "text/event-stream")
	send := func(frame string) {
		fmt.Fprint(w, frame)
		flusher.Flush()
	}

	w.WriteHeader(http.StatusOK)
	flusher.Flush()
	if initial != nil {
		send(sseFrame(*initial))
	}

	ticker := time.NewTicker(h.heartbeat)
	defer ticker.Stop()
	for {
		select {
		case e, ok := <-events:
			if !ok {
				return
			}
			send(sseFrame(e))
		case <-ticker.C:
			send(": keep-alive\n\n")
		case <-r.Context().Done():
			return
		}
	}
}

// sseFrame formats e as a server-sent event.
func sseFrame(e event) string {
	data, _ := json.Marshal(e) // cannot fail for this type
	return "data: " + string(data) + "\n\n"
}
