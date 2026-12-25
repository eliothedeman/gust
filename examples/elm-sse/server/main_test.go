//go:build !(js && wasm)

package main

import (
	"bufio"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWriteMetricFrame(t *testing.T) {
	var buffer bytes.Buffer
	if err := writeMetric(&buffer, metric{Value: 7, At: "now"}); err != nil {
		t.Fatal(err)
	}
	frame := buffer.String()
	for _, part := range []string{"event: metric\n", "id: 7\n", `"value":7`, `"at":"now"`, "\n\n"} {
		if !strings.Contains(frame, part) {
			t.Errorf("frame %q does not contain %q", frame, part)
		}
	}
}

func TestMetricsHandlerStreamsAndCancels(t *testing.T) {
	server := httptest.NewServer(withCORS(http.HandlerFunc(serveMetrics)))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.Header.Get("Content-Type") != "text/event-stream" || response.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("stream headers = %v", response.Header)
	}
	line := make(chan string, 1)
	go func() {
		value, _ := bufio.NewReader(response.Body).ReadString('\n')
		line <- value
	}()
	select {
	case got := <-line:
		if got != "event: metric\n" {
			t.Fatalf("first line = %q, want event: metric", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the initial metric")
	}
	cancel()
}
