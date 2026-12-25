//go:build !(js && wasm)

package main

import (
	"errors"
	"testing"
)

func TestNotesCommandLifecycle(t *testing.T) {
	model, cmd := initModel()
	if !model.Loading || cmd == nil {
		t.Fatalf("init = %+v, %v; want loading and a load command", model, cmd)
	}
	model, cmd = update(model, notesLoadedMsg{notes: []Note{{ID: 1, Text: "from API"}}})
	if cmd != nil || model.Loading || len(model.Notes) != 1 {
		t.Fatalf("loaded model = %+v, cmd %v", model, cmd)
	}
	model, _ = update(model, draftChangedMsg{value: "  new note  "})
	model, cmd = update(model, saveRequestedMsg{})
	if !model.Saving || cmd == nil {
		t.Fatalf("save did not start a command: %+v, %v", model, cmd)
	}
	model, _ = update(model, noteCreatedMsg{note: Note{ID: 2, Text: "new note"}})
	if model.Saving || model.Draft != "" || len(model.Notes) != 2 {
		t.Fatalf("created model = %+v", model)
	}
}

func TestNotesValidationAndFailures(t *testing.T) {
	model := Model{Draft: "  "}
	next, cmd := update(model, saveRequestedMsg{})
	if cmd != nil || next.Error == "" || next.Saving {
		t.Fatalf("blank save = %+v, %v; want validation error", next, cmd)
	}
	next, cmd = update(Model{Loading: true, Saving: true}, requestFailedMsg{operation: "load", err: errors.New("offline")})
	if cmd != nil || next.Loading || next.Saving || next.Error == "" {
		t.Fatalf("failure = %+v, %v; want cleared pending flags and error", next, cmd)
	}
	next, cmd = update(Model{Draft: "hello", Saving: true}, saveRequestedMsg{})
	if cmd != nil || !next.Saving {
		t.Fatalf("duplicate save started another command: %+v, %v", next, cmd)
	}
}
