//go:build !(js && wasm)

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestChatHistoryAndValidation(t *testing.T) {
	store := newChatStore()
	handler := withCORS(store.routes())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/messages", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d", response.Code)
	}
	var messages []message
	if err := json.Unmarshal(response.Body.Bytes(), &messages); err != nil || len(messages) != 0 {
		t.Fatalf("initial history = %+v, %v", messages, err)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/messages", bytes.NewBufferString(`{"author":" ","text":"hello"}`)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("blank author status = %d, want 400", response.Code)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/messages", bytes.NewBufferString(`{"author":" Ada ","text":" hello "}`)))
	if response.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body %s", response.Code, response.Body.String())
	}
	var created message
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil || created.Author != "Ada" || created.Text != "hello" {
		t.Fatalf("created message = %+v, %v", created, err)
	}
}

func TestChatPublishesPostToSSE(t *testing.T) {
	store := newChatStore()
	server := httptest.NewServer(store.routes())
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("Content-Type = %q", response.Header.Get("Content-Type"))
	}

	postResponse, err := http.Post(server.URL+"/api/messages", "application/json", strings.NewReader(`{"author":"Ada","text":"live"}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, postResponse.Body)
	postResponse.Body.Close()
	if postResponse.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d", postResponse.StatusCode)
	}

	frame := make(chan string, 1)
	go func() {
		reader := bufio.NewReader(response.Body)
		var text strings.Builder
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			text.WriteString(line)
			if line == "\n" {
				frame <- text.String()
				return
			}
		}
	}()
	select {
	case got := <-frame:
		if !strings.Contains(got, "event: message") || !strings.Contains(got, `"text":"live"`) {
			t.Fatalf("SSE frame = %q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the published chat event")
	}
}
