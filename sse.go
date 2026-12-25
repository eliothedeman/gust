package gust

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ServerEvent is one event decoded from a text/event-stream response. Name
// defaults to "message" when the stream omits an event field. Data joins
// multiple data lines with a newline, as required by SSE.
type ServerEvent struct {
	Name string
	Data string
	ID   string
}

// SSEState describes the connection state reported by [SSE].
type SSEState string

const (
	SSEConnecting   SSEState = "connecting"
	SSEOpen         SSEState = "open"
	SSEReconnecting SSEState = "reconnecting"
	SSEClosed       SSEState = "closed"
)

// SSEStatus is sent to SSEHandlers.Status on connection transitions.
type SSEStatus struct {
	State SSEState
}

// SSEHandlers maps stream activity to application messages. Event may return
// an error for malformed application data; that error goes to Error and the
// stream remains connected. Status and Error are optional.
type SSEHandlers[Msg any] struct {
	Event  func(ServerEvent) (Msg, error)
	Status func(SSEStatus) Msg
	Error  func(error) Msg
}

// SSE returns a keyed subscription that consumes a server-sent event stream.
// It reconnects after EOF and transient HTTP/stream errors with bounded,
// context-aware backoff. A malformed request URL is permanent and closes the
// subscription after reporting the error. Cancellation closes the response
// body and stops the subscription without further callbacks.
func SSE[Msg any](key, url string, handlers SSEHandlers[Msg]) Subscription[Msg] {
	return NewSubscription[Msg](key, func(ctx context.Context, send Dispatch[Msg]) {
		streamSSE(ctx, url, handlers, send)
	})
}

func streamSSE[Msg any](ctx context.Context, url string, handlers SSEHandlers[Msg], send Dispatch[Msg]) {
	emit := func(msg Msg) {
		if ctx.Err() == nil {
			send(msg)
		}
	}
	status := func(state SSEState) {
		if handlers.Status != nil {
			emit(handlers.Status(SSEStatus{State: state}))
		}
	}
	fail := func(err error) {
		if err != nil && handlers.Error != nil {
			emit(handlers.Error(err))
		}
	}

	status(SSEConnecting)
	backoff := 250 * time.Millisecond
	for {
		if ctx.Err() != nil {
			return
		}
		req, err := newHTTPRequest(ctx, http.MethodGet, url, map[string]string{"Accept": "text/event-stream"}, nil)
		if err != nil {
			fail(err)
			status(SSEClosed)
			return
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			fail(err)
			status(SSEReconnecting)
			if !waitSSERetry(ctx, backoff) {
				return
			}
			backoff = nextSSEBackoff(backoff)
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			fail(&HTTPError{StatusCode: resp.StatusCode, Status: resp.Status, Body: body})
			status(SSEReconnecting)
			if !waitSSERetry(ctx, backoff) {
				return
			}
			backoff = nextSSEBackoff(backoff)
			continue
		}
		if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(contentType), "text/event-stream") {
			resp.Body.Close()
			fail(fmt.Errorf("gust: SSE: unexpected Content-Type %q", contentType))
			status(SSEReconnecting)
			if !waitSSERetry(ctx, backoff) {
				return
			}
			backoff = nextSSEBackoff(backoff)
			continue
		}

		status(SSEOpen)
		err = consumeSSE(ctx, resp.Body, func(event ServerEvent) {
			if handlers.Event == nil || ctx.Err() != nil {
				return
			}
			msg, decodeErr := handlers.Event(event)
			if decodeErr != nil {
				fail(decodeErr)
				return
			}
			emit(msg)
		})
		resp.Body.Close()
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			err = io.EOF
		}
		fail(err)
		status(SSEReconnecting)
		if !waitSSERetry(ctx, backoff) {
			return
		}
		backoff = nextSSEBackoff(backoff)
	}
}

func nextSSEBackoff(current time.Duration) time.Duration {
	next := current * 2
	if next > 2*time.Second {
		return 2 * time.Second
	}
	return next
}

func waitSSERetry(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// consumeSSE reads a stream until EOF, an error, or cancellation. Closing the
// body from an AfterFunc interrupts a blocked read when the context ends.
func consumeSSE(ctx context.Context, body io.ReadCloser, onEvent func(ServerEvent)) error {
	stopClose := context.AfterFunc(ctx, func() { body.Close() })
	defer stopClose()
	reader := bufio.NewReader(body)
	var parser sseParser
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			if event, ok := parser.push(line); ok {
				onEvent(event)
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				if event, ok := parser.finish(); ok {
					onEvent(event)
				}
				return nil
			}
			return err
		}
	}
}

// sseParser implements the line-oriented SSE framing rules. The last event ID
// survives event boundaries, while data and event name do not.
type sseParser struct {
	data   []string
	name   string
	id     string
	lastID string
	hasID  bool
}

func (p *sseParser) push(line string) (ServerEvent, bool) {
	if line == "" {
		return p.dispatch()
	}
	if strings.HasPrefix(line, ":") {
		return ServerEvent{}, false
	}
	field, value, found := strings.Cut(line, ":")
	if !found {
		value = ""
	} else if strings.HasPrefix(value, " ") {
		value = value[1:]
	}
	switch field {
	case "data":
		p.data = append(p.data, value)
	case "event":
		p.name = value
	case "id":
		if !strings.ContainsRune(value, '\x00') {
			p.id, p.hasID = value, true
		}
	}
	return ServerEvent{}, false
}

func (p *sseParser) dispatch() (ServerEvent, bool) {
	if len(p.data) == 0 && p.name == "" && !p.hasID {
		return ServerEvent{}, false
	}
	if p.hasID {
		p.lastID = p.id
	}
	event := ServerEvent{Name: p.name, Data: strings.Join(p.data, "\n"), ID: p.lastID}
	if event.Name == "" {
		event.Name = "message"
	}
	p.data = nil
	p.name = ""
	p.id = ""
	p.hasID = false
	return event, true
}

func (p *sseParser) finish() (ServerEvent, bool) {
	return p.dispatch()
}
