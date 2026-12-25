//go:build !(js && wasm)

package main

import "testing"

func applyCounter(model Model, msg Msg) Model {
	next, _ := update(model, msg)
	return next
}

func TestCounterTransitions(t *testing.T) {
	model, cmd := initModel()
	if cmd != nil || model.Step != 1 {
		t.Fatalf("init = %+v, %v; want step 1 and no command", model, cmd)
	}
	model = applyCounter(model, incrementMsg{})
	model = applyCounter(model, incrementMsg{})
	if model.Count != 2 {
		t.Fatalf("count = %d, want 2", model.Count)
	}
	model = applyCounter(model, stepInputMsg{value: "3"})
	model = applyCounter(model, decrementMsg{})
	if model.Count != -1 || model.Step != 3 {
		t.Fatalf("model = %+v, want count -1 and step 3", model)
	}
	model = applyCounter(model, resetMsg{})
	if model.Count != 0 {
		t.Fatalf("count after reset = %d, want 0", model.Count)
	}
}

func TestCounterRejectsInvalidStep(t *testing.T) {
	model := Model{Count: 4, Step: 2}
	next := applyCounter(model, stepInputMsg{value: "0"})
	if next.Step != 2 || next.Count != 4 || next.Error == "" {
		t.Fatalf("invalid step changed model unexpectedly: %+v", next)
	}
	next = applyCounter(next, stepInputMsg{value: "not-a-number"})
	if next.Step != 2 || next.Error == "" {
		t.Fatalf("non-numeric step changed model unexpectedly: %+v", next)
	}
	next = applyCounter(next, stepInputMsg{value: "5"})
	if next.Step != 5 || next.Error != "" {
		t.Fatalf("valid step was not accepted: %+v", next)
	}
}
