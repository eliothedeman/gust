package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/eliothedeman/gust"
)

const notesAPI = "http://127.0.0.1:8081/api/notes"

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type Model struct {
	Notes   []Note
	Draft   string
	Loading bool
	Saving  bool
	Error   string
}

type Msg interface{ notesMsg() }

type loadRequestedMsg struct{}
type notesLoadedMsg struct{ notes []Note }
type draftChangedMsg struct{ value string }
type saveRequestedMsg struct{}
type noteCreatedMsg struct{ note Note }
type requestFailedMsg struct {
	operation string
	err       error
}

func (loadRequestedMsg) notesMsg() {}
func (notesLoadedMsg) notesMsg()   {}
func (draftChangedMsg) notesMsg()  {}
func (saveRequestedMsg) notesMsg() {}
func (noteCreatedMsg) notesMsg()   {}
func (requestFailedMsg) notesMsg() {}

func initModel() (Model, gust.Cmd[Msg]) {
	return Model{Loading: true}, loadNotes()
}

func loadNotes() gust.Cmd[Msg] {
	return gust.HTTP[Msg](gust.HTTPRequest{URL: notesAPI}, func(response gust.HTTPResponse) (Msg, error) {
		var notes []Note
		if err := json.Unmarshal(response.Body, &notes); err != nil {
			return nil, err
		}
		return notesLoadedMsg{notes: notes}, nil
	}, func(err error) Msg {
		return requestFailedMsg{operation: "load", err: err}
	})
}

type noteInput struct {
	Text string `json:"text"`
}

func saveNote(text string) gust.Cmd[Msg] {
	body, err := json.Marshal(noteInput{Text: text})
	if err != nil {
		return noteFailure("save", err)
	}
	return gust.HTTP[Msg](gust.HTTPRequest{
		Method: "POST", URL: notesAPI,
		Header: map[string]string{"Content-Type": "application/json"},
		Body:   body,
	}, func(response gust.HTTPResponse) (Msg, error) {
		var note Note
		if err := json.Unmarshal(response.Body, &note); err != nil {
			return nil, err
		}
		return noteCreatedMsg{note: note}, nil
	}, func(err error) Msg {
		return requestFailedMsg{operation: "save", err: err}
	})
}

func noteFailure(operation string, err error) gust.Cmd[Msg] {
	return func(_ context.Context, send gust.Dispatch[Msg]) {
		send(requestFailedMsg{operation: operation, err: err})
	}
}

func update(model Model, msg Msg) (Model, gust.Cmd[Msg]) {
	switch msg := msg.(type) {
	case loadRequestedMsg:
		if model.Loading {
			return model, nil
		}
		model.Loading = true
		model.Error = ""
		return model, loadNotes()
	case notesLoadedMsg:
		model.Notes = append([]Note(nil), msg.notes...)
		model.Loading = false
	case draftChangedMsg:
		model.Draft = msg.value
	case saveRequestedMsg:
		text := strings.TrimSpace(model.Draft)
		if model.Saving {
			return model, nil
		}
		if text == "" {
			model.Error = "Write a note before saving."
			return model, nil
		}
		model.Saving = true
		model.Error = ""
		return model, saveNote(text)
	case noteCreatedMsg:
		model.Notes = append(append([]Note(nil), model.Notes...), msg.note)
		model.Draft = ""
		model.Saving = false
	case requestFailedMsg:
		model.Loading = false
		model.Saving = false
		model.Error = fmt.Sprintf("%s failed: %v", msg.operation, msg.err)
	}
	return model, nil
}

func view(model Model, send gust.Dispatch[Msg]) gust.VNode {
	return gust.Main(gust.Props{gust.Class("elm-app")},
		gust.P(gust.Props{gust.Class("eyebrow")}, gust.Text("Example 03 · HTTP commands")),
		gust.H1(nil, gust.Text("Notes API")),
		gust.P(gust.Props{gust.Class("lede")}, gust.Text("Update returns commands for GET and POST. Responses become messages, so the view never performs I/O.")),
		gust.Section(gust.Props{gust.Class("card")},
			gust.Div(gust.Props{gust.Class("section-heading")},
				gust.H2(nil, gust.Text("Notes from the backend")),
				gust.Button(gust.Props{gust.Class("secondary"), gust.Disabled(model.Loading), gust.OnClick(func() { send(loadRequestedMsg{}) })}, gust.Text("Refresh")),
			),
			gust.When(model.Loading, gust.P(gust.Props{gust.Class("status")}, gust.Text("Loading notes…"))),
			gust.When(model.Error != "", gust.P(gust.Props{gust.Class("error"), gust.Role("alert")}, gust.Text(model.Error))),
			gust.Ul(gust.Props{gust.Class("note-list")}, gust.Map(model.Notes, func(note Note) gust.VNode {
				return gust.Li(nil, gust.Text(note.Text))
			})),
			gust.When(!model.Loading && len(model.Notes) == 0, gust.P(gust.Props{gust.Class("empty")}, gust.Text("No notes yet. Add the first one below."))),
			gust.Form(gust.Props{gust.Class("note-form"), gust.OnSubmit(func(event gust.Event) {
				event.PreventDefault()
				send(saveRequestedMsg{})
			})},
				gust.Input(gust.Props{
					gust.AriaLabel("Note text"),
					gust.Placeholder("A note for the backend"),
					gust.Value(model.Draft),
					gust.OnInput(func(event gust.Event) { send(draftChangedMsg{value: event.Value}) }),
				}),
				gust.Button(gust.Props{gust.Type("submit"), gust.Disabled(model.Saving || strings.TrimSpace(model.Draft) == "")}, gust.Text("Save note")),
			),
			gust.When(model.Saving, gust.P(gust.Props{gust.Class("status")}, gust.Text("Saving…"))),
		),
		gust.P(gust.Props{gust.Class("hint")}, gust.Text("Run the API with: go run ./examples/elm-http/server")),
	)
}

func newProgram() gust.Program[Model, Msg] {
	return gust.Program[Model, Msg]{Init: initModel, Update: update, View: view}
}
