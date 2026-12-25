//go:build !(js && wasm)

package gust

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSSEParserFrames(t *testing.T) {
	var parser sseParser
	lines := []string{
		": keep-alive",
		"event: metric",
		"id: 41",
		"data: first",
		"data: second",
		"",
		"data: next",
		"",
	}
	var events []ServerEvent
	for _, line := range lines {
		if event, ok := parser.push(line); ok {
			events = append(events, event)
		}
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	if got := events[0]; got.Name != "metric" || got.Data != "first\nsecond" || got.ID != "41" {
		t.Fatalf("first event = %+v, want named multiline event with ID", got)
	}
	if got := events[1]; got.Name != "message" || got.Data != "next" || got.ID != "41" {
		t.Fatalf("second event = %+v, want default name and persistent ID", got)
	}
}

func TestConsumeSSEFlushesFinalEvent(t *testing.T) {
	body := io.NopCloser(strings.NewReader("data: one\r\n\r\ndata: two"))
	var events []ServerEvent
	if err := consumeSSE(context.Background(), body, func(event ServerEvent) { events = append(events, event) }); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Data != "one" || events[1].Data != "two" {
		t.Fatalf("events = %+v, want one and two", events)
	}
}

func TestSSEReconnectsAndStopsOnCancellation(t *testing.T) {
	var requests atomic.Int32
	secondRequest := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("response writer does not flush")
			return
		}
		requestNumber := requests.Add(1)
		if requestNumber == 2 {
			close(secondRequest)
		}
		fmt.Fprintf(w, "data: event-%d\n\n", requestNumber)
		flusher.Flush()
		if requestNumber > 1 {
			<-r.Context().Done()
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	messages := make(chan string, 4)
	errorsSeen := make(chan error, 4)
	done := make(chan struct{})
	go func() {
		streamSSE(ctx, server.URL, SSEHandlers[string]{
			Event: func(event ServerEvent) (string, error) { return event.Data, nil },
			Error: func(err error) string { errorsSeen <- err; return "" },
		}, func(msg string) {
			if msg != "" {
				messages <- msg
			}
		})
		close(done)
	}()
	for _, want := range []string{"event-1", "event-2"} {
		select {
		case got := <-messages:
			if got != want {
				t.Fatalf("event = %q, want %q", got, want)
			}
		case <-time.After(4 * time.Second):
			t.Fatalf("timed out waiting for %s", want)
		}
	}
	<-secondRequest
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SSE subscription did not stop after cancellation")
	}
	if requests.Load() < 2 {
		t.Fatalf("requests = %d, want at least 2", requests.Load())
	}
}

func TestSSEReportsPermanentRequestError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	messages := make(chan SSEStatus, 2)
	errorsSeen := make(chan error, 1)
	streamSSE(ctx, "://bad-url", SSEHandlers[string]{
		Status: func(status SSEStatus) string { messages <- status; return "" },
		Error:  func(err error) string { errorsSeen <- err; return "" },
	}, func(string) {})
	select {
	case err := <-errorsSeen:
		if err == nil {
			t.Fatal("nil request error")
		}
	default:
		t.Fatal("missing request error")
	}
	close(messages)
	var states []SSEState
	for status := range messages {
		states = append(states, status.State)
	}
	if len(states) != 2 || states[0] != SSEConnecting || states[1] != SSEClosed {
		t.Fatalf("states = %v, want connecting then closed", states)
	}
}
