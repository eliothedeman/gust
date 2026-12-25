package devtools

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eliothedeman/check"
)

// openEvents connects to the dev server's event stream.
func openEvents(t *testing.T, url string) (io.ReadCloser, *bufio.Reader) {
	t.Helper()
	res, err := http.Get(url + eventPath)
	check.Nil(err)
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		t.Fatalf("event stream: status %d", res.StatusCode)
	}
	if got := res.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("event stream: Content-Type %q", got)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res.Body, bufio.NewReader(res.Body)
}

// readFrame reads one frame of an event stream, comments included.
func readFrame(br *bufio.Reader) (string, error) {
	var frame strings.Builder
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return "", err
		}
		frame.WriteString(line)
		if line == "\n" {
			return frame.String(), nil
		}
	}
}

// nextFrame reads the next frame, failing the test if none arrives.
func nextFrame(t *testing.T, body io.ReadCloser, br *bufio.Reader) string {
	t.Helper()
	type result struct {
		frame string
		err   error
	}
	done := make(chan result, 1)
	go func() {
		frame, err := readFrame(br)
		done <- result{frame, err}
	}()
	select {
	case r := <-done:
		check.Nil(r.err, "reading event stream")
		return r.frame
	case <-time.After(10 * time.Second):
		body.Close()
		t.Fatal("no event arrived")
		return ""
	}
}

// nextEvent reads the next event, skipping keep-alive comments.
func nextEvent(t *testing.T, body io.ReadCloser, br *bufio.Reader) event {
	t.Helper()
	for {
		frame := nextFrame(t, body, br)
		if strings.HasPrefix(frame, ":") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(frame, "data:"))
		var e event
		check.Nil(json.Unmarshal([]byte(data), &e))
		return e
	}
}

func TestHubStreamsBuildEvents(t *testing.T) {
	defer recoverCheck(t)
	h := newHub(time.Hour)
	srv := httptest.NewServer(newSiteHandler(t.TempDir(), t.TempDir(), h, Shell{}))
	t.Cleanup(srv.Close)
	body, br := openEvents(t, srv.URL)

	h.buildStarted()
	check.Eq(nextFrame(t, body, br), "data: {\"kind\":\"building\"}\n\n")

	h.buildFailed("# pkg\n./main.go:1:1: boom")
	e := event{Kind: eventKindError, Message: "# pkg\n./main.go:1:1: boom"}
	// The compiler's output is JSON encoded, so it stays on one line.
	frame := nextFrame(t, body, br)
	check.Eq(strings.Count(frame, "\n"), 2)
	encoded, _ := json.Marshal(e)
	check.Eq(frame, "data: "+string(encoded)+"\n\n")

	h.buildSucceeded()
	check.Eq(nextFrame(t, body, br), "data: {\"kind\":\"reload\"}\n\n")

	h.assetsChanged()
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})
}

func TestHubSendsStateOnConnect(t *testing.T) {
	defer recoverCheck(t)
	h := newHub(time.Hour)
	srv := httptest.NewServer(newSiteHandler(t.TempDir(), t.TempDir(), h, Shell{}))
	t.Cleanup(srv.Close)
	failure := event{Kind: eventKindError, Message: "boom"}

	// A page that opens while the last build failed starts with the error.
	h.buildFailed("boom")
	body, br := openEvents(t, srv.URL)
	check.Eq(nextEvent(t, body, br), failure)

	// An asset change reloads pages but does not clear a build error: the
	// binary served is still the stale one.
	h.assetsChanged()
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})
	body.Close()
	body, br = openEvents(t, srv.URL)
	check.Eq(nextEvent(t, body, br), failure)
	body.Close()

	// While a rebuild runs the last error still describes the served binary.
	h.buildStarted()
	body, br = openEvents(t, srv.URL)
	check.Eq(nextEvent(t, body, br), failure)
	h.buildSucceeded()
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})
	body.Close()
	body, br = openEvents(t, srv.URL)
	h.assetsChanged()
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})
}

func TestHubSendsBuildingStateOnConnect(t *testing.T) {
	defer recoverCheck(t)
	h := newHub(time.Hour)
	srv := httptest.NewServer(newSiteHandler(t.TempDir(), t.TempDir(), h, Shell{}))
	t.Cleanup(srv.Close)
	h.buildStarted()
	body, br := openEvents(t, srv.URL)
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindBuilding})
}

func TestHubKeepsStreamsAlive(t *testing.T) {
	defer recoverCheck(t)
	h := newHub(20 * time.Millisecond)
	srv := httptest.NewServer(newSiteHandler(t.TempDir(), t.TempDir(), h, Shell{}))
	t.Cleanup(srv.Close)
	body, br := openEvents(t, srv.URL)
	check.Eq(nextFrame(t, body, br), ": keep-alive\n\n")
}

func TestHubForgetsDisconnectedPages(t *testing.T) {
	defer recoverCheck(t)
	h := newHub(time.Hour)
	srv := httptest.NewServer(newSiteHandler(t.TempDir(), t.TempDir(), h, Shell{}))
	t.Cleanup(srv.Close)
	body, _ := openEvents(t, srv.URL)
	waitFor(t, "the page to be registered", func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return len(h.pages) == 1
	})
	body.Close()
	waitFor(t, "the page to be forgotten", func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return len(h.pages) == 0
	})
}
