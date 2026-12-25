//go:build !(js && wasm)

package gust

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type httpTestMsg struct {
	value string
	err   error
}

func TestHTTPCommandDecodesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get("X-Test"); got != "yes" {
			t.Errorf("X-Test = %q, want yes", got)
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != "payload" {
			t.Errorf("body = %q, want payload", body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer server.Close()

	cmd := HTTP[httpTestMsg](HTTPRequest{
		Method: http.MethodPost,
		URL:    server.URL,
		Header: map[string]string{"X-Test": "yes"},
		Body:   []byte("payload"),
	}, func(response HTTPResponse) (httpTestMsg, error) {
		if response.StatusCode != http.StatusCreated {
			t.Errorf("status = %d, want 201", response.StatusCode)
		}
		return httpTestMsg{value: string(response.Body)}, nil
	}, func(err error) httpTestMsg { return httpTestMsg{err: err} })

	var got httpTestMsg
	cmd(context.Background(), func(msg httpTestMsg) { got = msg })
	if got.err != nil || got.value != `{"ok":true}` {
		t.Fatalf("message = %+v, want decoded response", got)
	}
}

func TestHTTPCommandReportsStatusAndDecodeErrors(t *testing.T) {
	t.Run("status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			fmt.Fprint(w, "invalid note")
		}))
		defer server.Close()
		called := false
		cmd := HTTP[httpTestMsg](HTTPRequest{URL: server.URL}, func(HTTPResponse) (httpTestMsg, error) {
			called = true
			return httpTestMsg{}, nil
		}, func(err error) httpTestMsg { return httpTestMsg{err: err} })
		var got httpTestMsg
		cmd(context.Background(), func(msg httpTestMsg) { got = msg })
		var httpErr *HTTPError
		if !errors.As(got.err, &httpErr) || httpErr.StatusCode != http.StatusUnprocessableEntity || string(httpErr.Body) != "invalid note" {
			t.Fatalf("error = %#v, want HTTP 422 with body", got.err)
		}
		if called {
			t.Fatal("decoder called for a non-2xx response")
		}
	})

	t.Run("decode", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "not json")
		}))
		defer server.Close()
		want := errors.New("bad json")
		cmd := HTTP[httpTestMsg](HTTPRequest{URL: server.URL}, func(HTTPResponse) (httpTestMsg, error) {
			return httpTestMsg{}, want
		}, func(err error) httpTestMsg { return httpTestMsg{err: err} })
		var got httpTestMsg
		cmd(context.Background(), func(msg httpTestMsg) { got = msg })
		if !errors.Is(got.err, want) {
			t.Fatalf("error = %v, want %v", got.err, want)
		}
	})
}

func TestHTTPCommandHonorsCancellation(t *testing.T) {
	requestStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-r.Context().Done()
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	messages := make(chan httpTestMsg, 1)
	cmd := HTTP[httpTestMsg](HTTPRequest{URL: server.URL}, func(HTTPResponse) (httpTestMsg, error) {
		return httpTestMsg{value: "unexpected"}, nil
	}, func(err error) httpTestMsg { return httpTestMsg{err: err} })
	go func() {
		cmd(ctx, func(msg httpTestMsg) { messages <- msg })
		close(done)
	}()
	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not start")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("HTTP command did not stop after cancellation")
	}
	select {
	case msg := <-messages:
		t.Fatalf("unexpected message after cancellation: %+v", msg)
	default:
	}
}

func TestHTTPRequestDefaultsToGET(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		fmt.Fprint(w, "ok")
	}))
	defer server.Close()
	req, err := newHTTPRequest(context.Background(), "", server.URL, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodGet {
		t.Fatalf("method = %s, want GET", req.Method)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.TrimSpace(string(body)) != "ok" {
		t.Fatalf("body = %q, want ok", body)
	}
}
