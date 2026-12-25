//go:build !(js && wasm)

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type message struct {
	ID        int    `json:"id"`
	Author    string `json:"author"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

type chatStore struct {
	mu          sync.RWMutex
	messages    []message
	nextID      int
	subscribers map[chan message]struct{}
}

func newChatStore() *chatStore {
	return &chatStore{nextID: 1, subscribers: map[chan message]struct{}{}}
}

func newChatHandler() http.Handler {
	store := newChatStore()
	store.messages = []message{{ID: 1, Author: "Gust", Text: "Welcome to the HTTP + SSE chat.", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}}
	store.nextID = 2
	return withCORS(store.routes())
}

func (s *chatStore) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/messages", s.handleMessages)
	mux.HandleFunc("/api/events", s.handleEvents)
	return mux
}

func (s *chatStore) handleMessages(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		messages := append([]message(nil), s.messages...)
		s.mu.RUnlock()
		writeChatJSON(w, http.StatusOK, messages)
	case http.MethodPost:
		var input struct {
			Author string `json:"author"`
			Text   string `json:"text"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&input); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		input.Author = strings.TrimSpace(input.Author)
		input.Text = strings.TrimSpace(input.Text)
		if input.Author == "" || input.Text == "" {
			http.Error(w, "author and text must not be blank", http.StatusBadRequest)
			return
		}
		message := s.addMessage(input.Author, input.Text)
		s.publish(message)
		writeChatJSON(w, http.StatusCreated, message)
	default:
		w.Header().Set("Allow", "GET, POST, OPTIONS")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *chatStore) addMessage(author, text string) message {
	s.mu.Lock()
	defer s.mu.Unlock()
	message := message{ID: s.nextID, Author: author, Text: text, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	s.nextID++
	s.messages = append(s.messages, message)
	return message
}

func (s *chatStore) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, OPTIONS")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is unsupported", http.StatusInternalServerError)
		return
	}
	events := make(chan message, 32)
	s.mu.Lock()
	s.subscribers[events] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subscribers, events)
		s.mu.Unlock()
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()
	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case message := <-events:
			if err := writeChatEvent(w, message); err != nil {
				return
			}
			flusher.Flush()
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": keep-alive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// publish never lets a slow browser block the API or other subscribers. A
// slow subscriber loses its oldest queued event and receives the newest one.
func (s *chatStore) publish(message message) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for events := range s.subscribers {
		select {
		case events <- message:
		default:
			select {
			case <-events:
			default:
			}
			select {
			case events <- message:
			default:
			}
		}
	}
}

func writeChatEvent(w io.Writer, message message) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "event: message\ndata: %s\n\n", data)
	return err
}

func writeChatJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8083", "address for the chat API and event stream")
	flag.Parse()
	log.Printf("chat API listening on http://%s", *addr)
	// No WriteTimeout: SSE connections are intentionally long-lived.
	log.Fatal(http.ListenAndServe(*addr, newChatHandler()))
}
