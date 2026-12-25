//go:build !(js && wasm)

package main

import "testing"

func applyTodos(model Model, msg Msg) Model {
	next, _ := update(model, msg)
	return next
}

func TestTodoAddToggleDeleteAndClear(t *testing.T) {
	model := Model{Filter: FilterAll, NextID: 1}
	model = applyTodos(model, draftChangedMsg{value: "  "})
	model = applyTodos(model, addRequestedMsg{})
	if len(model.Todos) != 0 {
		t.Fatalf("blank draft added a todo: %+v", model.Todos)
	}
	model = applyTodos(model, draftChangedMsg{value: "  Write tests  "})
	model = applyTodos(model, addRequestedMsg{})
	if len(model.Todos) != 1 || model.Todos[0].Text != "Write tests" || model.Draft != "" || model.NextID != 2 {
		t.Fatalf("add produced %+v", model)
	}
	original := model.Todos
	model = applyTodos(model, toggleMsg{id: 1})
	if !model.Todos[0].Done || original[0].Done {
		t.Fatalf("toggle mutated the old model or did not toggle: new=%+v old=%+v", model.Todos, original)
	}
	model = applyTodos(model, draftChangedMsg{value: "Second"})
	model = applyTodos(model, addRequestedMsg{})
	model = applyTodos(model, clearCompletedMsg{})
	if len(model.Todos) != 1 || model.Todos[0].Text != "Second" {
		t.Fatalf("clear completed left %+v", model.Todos)
	}
	model = applyTodos(model, deleteMsg{id: 2})
	if len(model.Todos) != 0 {
		t.Fatalf("delete left %+v", model.Todos)
	}
}

func TestTodoFiltersAndUnknownIDs(t *testing.T) {
	model := Model{Todos: []Todo{{ID: 1, Text: "one", Done: true}, {ID: 2, Text: "two"}}, Filter: FilterAll, NextID: 3}
	model = applyTodos(model, filterChangedMsg{filter: FilterActive})
	visible := visibleTodos(model)
	if len(visible) != 1 || visible[0].ID != 2 {
		t.Fatalf("active filter = %+v", visible)
	}
	model = applyTodos(model, filterChangedMsg{filter: FilterCompleted})
	visible = visibleTodos(model)
	if len(visible) != 1 || visible[0].ID != 1 {
		t.Fatalf("completed filter = %+v", visible)
	}
	before := model.Todos
	model = applyTodos(model, toggleMsg{id: 99})
	model = applyTodos(model, deleteMsg{id: 99})
	if len(model.Todos) != len(before) || model.Todos[0] != before[0] || model.Todos[1] != before[1] {
		t.Fatalf("unknown ID changed todos: %+v", model.Todos)
	}
}
