//go:build !(js && wasm)

package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"strings"
	"sync"
)

type note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type noteStore struct {
	mu     sync.RWMutex
	notes  []note
	nextID int
}

func newNoteStore() *noteStore {
	return &noteStore{nextID: 1}
}

func newNoteHandler() http.Handler {
	store := newNoteStore()
	store.notes = []note{{ID: 1, Text: "This note came from the Go backend."}}
	store.nextID = 2
	return withCORS(store.routes())
}

func (s *noteStore) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/notes", s.handleNotes)
	return mux
}

func (s *noteStore) handleNotes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		notes := append([]note(nil), s.notes...)
		s.mu.RUnlock()
		writeNoteJSON(w, http.StatusOK, notes)
	case http.MethodPost:
		var input struct {
			Text string `json:"text"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&input); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		input.Text = strings.TrimSpace(input.Text)
		if input.Text == "" {
			http.Error(w, "note text must not be blank", http.StatusBadRequest)
			return
		}
		s.mu.Lock()
		note := note{ID: s.nextID, Text: input.Text}
		s.nextID++
		s.notes = append(s.notes, note)
		s.mu.Unlock()
		writeNoteJSON(w, http.StatusCreated, note)
	default:
		w.Header().Set("Allow", "GET, POST, OPTIONS")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeNoteJSON(w http.ResponseWriter, status int, value any) {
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
	addr := flag.String("addr", "127.0.0.1:8081", "address for the notes API")
	flag.Parse()
	log.Printf("notes API listening on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, newNoteHandler()))
}
