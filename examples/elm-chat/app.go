package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/eliothedeman/gust"
)

const chatAPI = "http://127.0.0.1:8083/api"

type Message struct {
	ID        int    `json:"id"`
	Author    string `json:"author"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

type Model struct {
	Messages    []Message
	Author      string
	Draft       string
	Loading     bool
	Sending     bool
	Status      string
	Error       string
	StreamError string
}

type Msg interface{ chatMsg() }

type historyRequestedMsg struct{}
type historyLoadedMsg struct{ messages []Message }
type authorChangedMsg struct{ value string }
type draftChangedMsg struct{ value string }
type sendRequestedMsg struct{}
type messageSentMsg struct{ message Message }
type messageReceivedMsg struct{ message Message }
type requestFailedMsg struct {
	operation string
	err       error
}
type streamStatusMsg struct{ status gust.SSEStatus }
type streamFailedMsg struct{ err error }

func (historyRequestedMsg) chatMsg() {}
func (historyLoadedMsg) chatMsg()    {}
func (authorChangedMsg) chatMsg()    {}
func (draftChangedMsg) chatMsg()     {}
func (sendRequestedMsg) chatMsg()    {}
func (messageSentMsg) chatMsg()      {}
func (messageReceivedMsg) chatMsg()  {}
func (requestFailedMsg) chatMsg()    {}
func (streamStatusMsg) chatMsg()     {}
func (streamFailedMsg) chatMsg()     {}

func initModel() (Model, gust.Cmd[Msg]) {
	return Model{Author: "Anonymous", Loading: true, Status: string(gust.SSEConnecting)}, loadHistory()
}

func loadHistory() gust.Cmd[Msg] {
	return gust.HTTP[Msg](gust.HTTPRequest{URL: chatAPI + "/messages"}, func(response gust.HTTPResponse) (Msg, error) {
		var messages []Message
		if err := json.Unmarshal(response.Body, &messages); err != nil {
			return nil, err
		}
		return historyLoadedMsg{messages: messages}, nil
	}, func(err error) Msg { return requestFailedMsg{operation: "load history", err: err} })
}

type messageInput struct {
	Author string `json:"author"`
	Text   string `json:"text"`
}

func postMessage(author, text string) gust.Cmd[Msg] {
	body, err := json.Marshal(messageInput{Author: author, Text: text})
	if err != nil {
		return chatFailure("send", err)
	}
	return gust.HTTP[Msg](gust.HTTPRequest{
		Method: "POST", URL: chatAPI + "/messages",
		Header: map[string]string{"Content-Type": "application/json"},
		Body:   body,
	}, func(response gust.HTTPResponse) (Msg, error) {
		var message Message
		if err := json.Unmarshal(response.Body, &message); err != nil {
			return nil, err
		}
		return messageSentMsg{message: message}, nil
	}, func(err error) Msg { return requestFailedMsg{operation: "send", err: err} })
}

func chatFailure(operation string, err error) gust.Cmd[Msg] {
	return func(_ context.Context, send gust.Dispatch[Msg]) {
		send(requestFailedMsg{operation: operation, err: err})
	}
}

// mergeMessages makes the HTTP history and SSE delivery order irrelevant.
// The newest copy of an ID wins and the result is always ordered by ID.
func mergeMessages(current, incoming []Message) []Message {
	if len(current) == 0 && len(incoming) == 0 {
		return nil
	}
	byID := make(map[int]Message, len(current)+len(incoming))
	for _, message := range current {
		byID[message.ID] = message
	}
	for _, message := range incoming {
		byID[message.ID] = message
	}
	ids := make([]int, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	merged := make([]Message, 0, len(ids))
	for _, id := range ids {
		merged = append(merged, byID[id])
	}
	return merged
}

func update(model Model, msg Msg) (Model, gust.Cmd[Msg]) {
	switch msg := msg.(type) {
	case historyRequestedMsg:
		if model.Loading {
			return model, nil
		}
		model.Loading = true
		model.Error = ""
		return model, loadHistory()
	case historyLoadedMsg:
		model.Messages = mergeMessages(model.Messages, msg.messages)
		model.Loading = false
	case authorChangedMsg:
		model.Author = msg.value
	case draftChangedMsg:
		model.Draft = msg.value
	case sendRequestedMsg:
		author := strings.TrimSpace(model.Author)
		text := strings.TrimSpace(model.Draft)
		if model.Sending {
			return model, nil
		}
		if author == "" || text == "" {
			model.Error = "Author and message are required."
			return model, nil
		}
		model.Sending = true
		model.Error = ""
		return model, postMessage(author, text)
	case messageSentMsg:
		model.Messages = mergeMessages(model.Messages, []Message{msg.message})
		model.Sending = false
		// Do not erase text typed while the POST was in flight.
		if strings.TrimSpace(model.Draft) == strings.TrimSpace(msg.message.Text) {
			model.Draft = ""
		}
	case messageReceivedMsg:
		model.Messages = mergeMessages(model.Messages, []Message{msg.message})
	case requestFailedMsg:
		model.Loading = false
		model.Sending = false
		model.Error = fmt.Sprintf("%s failed: %v", msg.operation, msg.err)
	case streamStatusMsg:
		model.Status = string(msg.status.State)
		if msg.status.State == gust.SSEOpen {
			model.StreamError = ""
		}
	case streamFailedMsg:
		model.StreamError = msg.err.Error()
	}
	return model, nil
}

func subscriptions(_ Model) []gust.Subscription[Msg] {
	return []gust.Subscription[Msg]{gust.SSE[Msg]("chat-events", chatAPI+"/events", gust.SSEHandlers[Msg]{
		Event: func(event gust.ServerEvent) (Msg, error) {
			if event.Name != "message" {
				return nil, fmt.Errorf("unexpected SSE event %q", event.Name)
			}
			var message Message
			if err := json.Unmarshal([]byte(event.Data), &message); err != nil {
				return nil, err
			}
			return messageReceivedMsg{message: message}, nil
		},
		Status: func(status gust.SSEStatus) Msg { return streamStatusMsg{status: status} },
		Error:  func(err error) Msg { return streamFailedMsg{err: err} },
	})}
}

func view(model Model, send gust.Dispatch[Msg]) gust.VNode {
	return gust.Main(gust.Props{gust.Class("elm-app")},
		gust.P(gust.Props{gust.Class("eyebrow")}, gust.Text("Example 05 · HTTP + SSE")),
		gust.H1(nil, gust.Text("Live chat")),
		gust.P(gust.Props{gust.Class("lede")}, gust.Text("History arrives by HTTP, new messages arrive by SSE, and one update function merges both by ID. Open two browser tabs to see live delivery.")),
		gust.Section(gust.Props{gust.Class("card")},
			gust.Div(gust.Props{gust.Class("chat-heading")},
				gust.Span(gust.Props{gust.Class("status " + model.Status), gust.Role("status")}, gust.Text("stream: "+model.Status)),
				gust.Button(gust.Props{gust.Class("secondary"), gust.Disabled(model.Loading), gust.OnClick(func() { send(historyRequestedMsg{}) })}, gust.Text("Reload history")),
			),
			gust.When(model.Error != "", gust.P(gust.Props{gust.Class("error"), gust.Role("alert")}, gust.Text(model.Error))),
			gust.When(model.StreamError != "", gust.P(gust.Props{gust.Class("error"), gust.Role("alert")}, gust.Text("Stream: "+model.StreamError))),
			gust.When(model.Loading, gust.P(gust.Props{gust.Class("status-text")}, gust.Text("Loading history…"))),
			gust.Div(gust.Props{gust.Class("messages"), gust.AriaLive("polite")}, gust.Map(model.Messages, func(message Message) gust.VNode {
				return gust.Article(gust.Props{gust.Class("message")},
					gust.Header(nil,
						gust.Strong(nil, gust.Text(message.Author)),
						gust.Time(nil, gust.Text(message.CreatedAt)),
					),
					gust.P(nil, gust.Text(message.Text)),
				)
			})),
			gust.When(!model.Loading && len(model.Messages) == 0, gust.P(gust.Props{gust.Class("empty")}, gust.Text("No messages yet. Start the conversation."))),
			gust.Form(gust.Props{gust.Class("chat-form"), gust.OnSubmit(func(event gust.Event) {
				event.PreventDefault()
				send(sendRequestedMsg{})
			})},
				gust.Input(gust.Props{
					gust.AriaLabel("Author"), gust.Placeholder("Your name"), gust.Value(model.Author),
					gust.OnInput(func(event gust.Event) { send(authorChangedMsg{value: event.Value}) }),
				}),
				gust.Input(gust.Props{
					gust.AriaLabel("Message"), gust.Placeholder("Write a message"), gust.Value(model.Draft),
					gust.OnInput(func(event gust.Event) { send(draftChangedMsg{value: event.Value}) }),
				}),
				gust.Button(gust.Props{gust.Type("submit"), gust.Disabled(model.Sending || strings.TrimSpace(model.Author) == "" || strings.TrimSpace(model.Draft) == "")}, gust.Text("Send")),
			),
			gust.When(model.Sending, gust.P(gust.Props{gust.Class("status-text")}, gust.Text("Sending…"))),
		),
		gust.P(gust.Props{gust.Class("hint")}, gust.Text("Run the backend with: go run ./examples/elm-chat/server")),
	)
}

func newProgram() gust.Program[Model, Msg] {
	return gust.Program[Model, Msg]{Init: initModel, Update: update, View: view, Subscriptions: subscriptions}
}
