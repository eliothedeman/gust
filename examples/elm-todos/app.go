package main

import (
	"strconv"
	"strings"

	"github.com/eliothedeman/gust"
)

type Filter string

const (
	FilterAll       Filter = "all"
	FilterActive    Filter = "active"
	FilterCompleted Filter = "completed"
)

type Todo struct {
	ID   int
	Text string
	Done bool
}

type Model struct {
	Todos  []Todo
	Draft  string
	Filter Filter
	NextID int
}

type Msg interface{ todosMsg() }

type draftChangedMsg struct{ value string }
type addRequestedMsg struct{}
type toggleMsg struct{ id int }
type deleteMsg struct{ id int }
type clearCompletedMsg struct{}
type filterChangedMsg struct{ filter Filter }

func (draftChangedMsg) todosMsg()   {}
func (addRequestedMsg) todosMsg()   {}
func (toggleMsg) todosMsg()         {}
func (deleteMsg) todosMsg()         {}
func (clearCompletedMsg) todosMsg() {}
func (filterChangedMsg) todosMsg()  {}

func initModel() (Model, gust.Cmd[Msg]) {
	return Model{
		Todos:  []Todo{{ID: 1, Text: "Learn the Model → Update → View loop", Done: true}, {ID: 2, Text: "Build something with Gust"}},
		Filter: FilterAll,
		NextID: 3,
	}, nil
}

func update(model Model, msg Msg) (Model, gust.Cmd[Msg]) {
	switch msg := msg.(type) {
	case draftChangedMsg:
		model.Draft = msg.value
	case addRequestedMsg:
		text := strings.TrimSpace(model.Draft)
		if text == "" {
			return model, nil
		}
		id := model.NextID
		if id <= 0 {
			id = 1
		}
		model.Todos = append(append([]Todo(nil), model.Todos...), Todo{ID: id, Text: text})
		model.NextID = id + 1
		model.Draft = ""
	case toggleMsg:
		for i, todo := range model.Todos {
			if todo.ID == msg.id {
				todos := append([]Todo(nil), model.Todos...)
				todos[i].Done = !todos[i].Done
				model.Todos = todos
				break
			}
		}
	case deleteMsg:
		for i, todo := range model.Todos {
			if todo.ID == msg.id {
				todos := make([]Todo, 0, len(model.Todos)-1)
				todos = append(todos, model.Todos[:i]...)
				todos = append(todos, model.Todos[i+1:]...)
				model.Todos = todos
				break
			}
		}
	case clearCompletedMsg:
		hasCompleted := false
		for _, todo := range model.Todos {
			if todo.Done {
				hasCompleted = true
				break
			}
		}
		if hasCompleted {
			todos := make([]Todo, 0, len(model.Todos))
			for _, todo := range model.Todos {
				if !todo.Done {
					todos = append(todos, todo)
				}
			}
			model.Todos = todos
		}
	case filterChangedMsg:
		model.Filter = msg.filter
	}
	return model, nil
}

func visibleTodos(model Model) []Todo {
	visible := make([]Todo, 0, len(model.Todos))
	for _, todo := range model.Todos {
		if model.Filter == FilterActive && todo.Done || model.Filter == FilterCompleted && !todo.Done {
			continue
		}
		visible = append(visible, todo)
	}
	return visible
}

func view(model Model, send gust.Dispatch[Msg]) gust.VNode {
	visible := visibleTodos(model)
	active, completed := 0, 0
	for _, todo := range model.Todos {
		if todo.Done {
			completed++
		} else {
			active++
		}
	}
	return gust.Main(gust.Props{gust.Class("elm-app")},
		gust.P(gust.Props{gust.Class("eyebrow")}, gust.Text("Example 02 · composed state")),
		gust.H1(nil, gust.Text("Todos")),
		gust.P(gust.Props{gust.Class("lede")}, gust.Text("Forms, stable IDs, immutable slice updates, and derived filters—all still one pure update function.")),
		gust.Section(gust.Props{gust.Class("card")},
			gust.Form(gust.Props{
				gust.Class("todo-form"),
				gust.OnSubmit(func(event gust.Event) {
					event.PreventDefault()
					send(addRequestedMsg{})
				}),
			},
				gust.Input(gust.Props{
					gust.AriaLabel("New todo"),
					gust.Placeholder("What needs doing?"),
					gust.Value(model.Draft),
					gust.OnInput(func(event gust.Event) { send(draftChangedMsg{value: event.Value}) }),
				}),
				gust.Button(gust.Props{gust.Type("submit"), gust.Disabled(strings.TrimSpace(model.Draft) == "")}, gust.Text("Add")),
			),
			gust.Div(gust.Props{gust.Class("filters"), gust.AriaLabel("Filter todos")},
				filterButton(FilterAll, "All", model.Filter, send),
				filterButton(FilterActive, "Active", model.Filter, send),
				filterButton(FilterCompleted, "Completed", model.Filter, send),
			),
			gust.Ul(gust.Props{gust.Class("todo-list")}, gust.Map(visible, func(todo Todo) gust.VNode {
				class := ""
				if todo.Done {
					class = "done"
				}
				return gust.Li(gust.Props{gust.Class("todo-row")},
					gust.Label(gust.Props{gust.Class("todo-label")},
						gust.Input(gust.Props{
							gust.Type("checkbox"),
							gust.Checked(todo.Done),
							gust.OnChange(func() { send(toggleMsg{id: todo.ID}) }),
						}),
						gust.Span(gust.Props{gust.Class(class)}, gust.Text(todo.Text)),
					),
					gust.Button(gust.Props{gust.Class("secondary delete"), gust.AriaLabel("Delete " + todo.Text), gust.OnClick(func() { send(deleteMsg{id: todo.ID}) })}, gust.Text("Delete")),
				)
			})),
			gust.When(len(visible) == 0, gust.P(gust.Props{gust.Class("empty")}, gust.Text("No todos in this view."))),
			gust.Footer(gust.Props{gust.Class("todo-footer")},
				gust.Text(strconv.Itoa(active)+" active · "+strconv.Itoa(completed)+" completed"),
				gust.Button(gust.Props{gust.Class("secondary"), gust.Disabled(completed == 0), gust.OnClick(func() { send(clearCompletedMsg{}) })}, gust.Text("Clear completed")),
			),
		),
	)
}

func filterButton(filter Filter, label string, current Filter, send gust.Dispatch[Msg]) gust.VNode {
	class := "secondary"
	if filter == current {
		class = "selected"
	}
	return gust.Button(gust.Props{gust.Class(class), gust.AriaPressed(filter == current), gust.OnClick(func() { send(filterChangedMsg{filter: filter}) })}, gust.Text(label))
}

func newProgram() gust.Program[Model, Msg] {
	return gust.Program[Model, Msg]{Init: initModel, Update: update, View: view}
}
