package gust

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

// HTTPRequest describes one HTTP request made by [HTTP]. Header values are
// set with http.Header.Set. Body is sent as the request body when non-empty.
type HTTPRequest struct {
	Method string
	URL    string
	Header map[string]string
	Body   []byte
}

// HTTPResponse is the buffered response delivered to an HTTP decoder.
type HTTPResponse struct {
	StatusCode int
	Status     string
	Header     http.Header
	Body       []byte
}

// HTTPError reports a non-2xx HTTP response. Body contains the response body
// so applications can decode a backend's error format when needed.
type HTTPError struct {
	StatusCode int
	Status     string
	Body       []byte
}

func (e *HTTPError) Error() string {
	if e.Status != "" {
		return fmt.Sprintf("gust: HTTP request failed: %s", e.Status)
	}
	return fmt.Sprintf("gust: HTTP request failed with status %d", e.StatusCode)
}

// HTTP returns a command that performs one request and sends one message.
// decode is called only for 2xx responses. Request, response-read, status and
// decoding failures are sent through onError when it is non-nil. The command
// honors ctx and does not send a message after cancellation.
func HTTP[Msg any](request HTTPRequest, decode func(HTTPResponse) (Msg, error), onError func(error) Msg) Cmd[Msg] {
	return func(ctx context.Context, send Dispatch[Msg]) {
		if ctx.Err() != nil {
			return
		}
		if decode == nil {
			sendHTTPError(ctx, send, onError, fmt.Errorf("gust: HTTP: decode must not be nil"))
			return
		}
		req, err := newHTTPRequest(ctx, request.Method, request.URL, request.Header, request.Body)
		if err != nil {
			sendHTTPError(ctx, send, onError, err)
			return
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			sendHTTPError(ctx, send, onError, err)
			return
		}
		body, readErr := io.ReadAll(resp.Body)
		closeErr := resp.Body.Close()
		if readErr != nil {
			sendHTTPError(ctx, send, onError, readErr)
			return
		}
		if closeErr != nil {
			sendHTTPError(ctx, send, onError, closeErr)
			return
		}
		result := HTTPResponse{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Header:     resp.Header,
			Body:       body,
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			sendHTTPError(ctx, send, onError, &HTTPError{StatusCode: resp.StatusCode, Status: resp.Status, Body: body})
			return
		}
		msg, err := decode(result)
		if err != nil {
			sendHTTPError(ctx, send, onError, err)
			return
		}
		if ctx.Err() == nil {
			send(msg)
		}
	}
}

func sendHTTPError[Msg any](ctx context.Context, send Dispatch[Msg], onError func(error) Msg, err error) {
	if ctx.Err() == nil && onError != nil {
		send(onError(err))
	}
}

// newHTTPRequest is shared by HTTP and SSE so both use the same browser fetch
// settings and request construction behavior.
func newHTTPRequest(ctx context.Context, method, url string, header map[string]string, body []byte) (*http.Request, error) {
	if method == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("gust: create HTTP request: %w", err)
	}
	for key, value := range header {
		req.Header.Set(key, value)
	}
	setFetchMode(req)
	return req, nil
}
