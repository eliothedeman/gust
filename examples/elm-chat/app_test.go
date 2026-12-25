//go:build !(js && wasm)

package main

import (
	"errors"
	"testing"

	"github.com/eliothedeman/gust"
)

func TestMergeMessagesDeduplicatesAndSorts(t *testing.T) {
	current := []Message{{ID: 2, Text: "old"}, {ID: 1, Text: "first"}}
	merged := mergeMessages(current, []Message{{ID: 3, Text: "third"}, {ID: 2, Text: "new"}})
	if len(merged) != 3 || merged[0].ID != 1 || merged[1].ID != 2 || merged[1].Text != "new" || merged[2].ID != 3 {
		t.Fatalf("merged messages = %+v", merged)
	}
	if current[0].Text != "old" {
		t.Fatalf("merge mutated its input: %+v", current)
	}
}

func TestChatSendLifecycleAndLiveDeduplication(t *testing.T) {
	model := Model{Author: "  Ada  ", Draft: "  hello  "}
	next, cmd := update(model, sendRequestedMsg{})
	if !next.Sending || cmd == nil {
		t.Fatalf("valid send = %+v, %v; want a command", next, cmd)
	}
	message := Message{ID: 4, Author: "Ada", Text: "hello"}
	next, _ = update(next, messageReceivedMsg{message: message})
	next, _ = update(next, messageSentMsg{message: message})
	if next.Sending || next.Draft != "" || len(next.Messages) != 1 {
		t.Fatalf("sent/live messages were not merged: %+v", next)
	}
}

func TestChatValidationAndIndependentErrors(t *testing.T) {
	next, cmd := update(Model{}, sendRequestedMsg{})
	if cmd != nil || next.Error == "" || next.Sending {
		t.Fatalf("blank send = %+v, %v", next, cmd)
	}
	model := Model{Loading: true, Sending: true, Error: "http", StreamError: "stream"}
	model, _ = update(model, streamStatusMsg{status: gust.SSEStatus{State: gust.SSEOpen}})
	if model.Error != "http" || model.StreamError != "" {
		t.Fatalf("stream open erased the wrong error: %+v", model)
	}
	model, _ = update(model, requestFailedMsg{operation: "send", err: errors.New("offline")})
	if model.Loading || model.Sending || model.Error == "" {
		t.Fatalf("request failure did not clear pending state: %+v", model)
	}
}

func TestChatSubscriptionHasStableKey(t *testing.T) {
	subs := subscriptions(Model{})
	if len(subs) != 1 || subs[0].Key != "chat-events" || subs[0].Run == nil {
		t.Fatalf("subscriptions = %+v", subs)
	}
}
