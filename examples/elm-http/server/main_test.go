//go:build !(js && wasm)

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNoteHandlerCRUDAndCORS(t *testing.T) {
	handler := newNoteHandler()
	request := httptest.NewRequest(http.MethodGet, "/api/notes", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("GET response = %d, headers %v", response.Code, response.Header())
	}
	var notes []note
	if err := json.Unmarshal(response.Body.Bytes(), &notes); err != nil || len(notes) != 1 {
		t.Fatalf("GET notes = %+v, %v", notes, err)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/notes", bytes.NewBufferString(`{"text":"  from test  "}`))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body %s", response.Code, response.Body.String())
	}
	var created note
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil || created.Text != "from test" || created.ID != 2 {
		t.Fatalf("created note = %+v, %v", created, err)
	}

	request = httptest.NewRequest(http.MethodOptions, "/api/notes", nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Headers") != "Content-Type" {
		t.Fatalf("OPTIONS response = %d, headers %v", response.Code, response.Header())
	}
}

func TestNoteHandlerRejectsBlankNotes(t *testing.T) {
	handler := newNoteHandler()
	request := httptest.NewRequest(http.MethodPost, "/api/notes", bytes.NewBufferString(`{"text":"  "}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("blank POST status = %d, want 400", response.Code)
	}
}
