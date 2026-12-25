//go:build !(js && wasm)

package gust

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type elmTestMsg int

func elmTestProgram() Program[int, elmTestMsg] {
	return Program[int, elmTestMsg]{
		Init: func() (int, Cmd[elmTestMsg]) { return 1, nil },
		Update: func(model int, msg elmTestMsg) (int, Cmd[elmTestMsg]) {
			return model + int(msg), nil
		},
		View: func(model int, send Dispatch[elmTestMsg]) VNode {
			return Button(Props{OnClick(func() { send(1) })}, Text(strconv.Itoa(model)))
		},
	}
}

func waitElmTestSignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func TestElmRuntimeUpdateAndView(t *testing.T) {
	r := newElmRuntime(elmTestProgram())
	t.Cleanup(r.close)
	rendered := make(chan struct{}, 1)
	r.start(func() {
		select {
		case rendered <- struct{}{}:
		default:
		}
	})

	r.Send(2)
	if got := r.modelValue(); got != 3 {
		t.Fatalf("model after Send = %d, want 3", got)
	}
	waitElmTestSignal(t, rendered, "render invalidation")
	view := r.view()
	if view.str != "button" || len(view.kids) != 1 || view.kids[0].str != "3" {
		t.Fatalf("view = %+v, want a button containing 3", view)
	}
	prop, ok := view.props.get("onclick")
	if !ok {
		t.Fatal("view lost its onclick property")
	}
	handler, ok := prop.value.(func())
	if !ok {
		t.Fatalf("onclick has type %T, want func()", prop.value)
	}
	handler()
	if got := r.modelValue(); got != 4 {
		t.Fatalf("model after view dispatch = %d, want 4", got)
	}
}

func TestElmRuntimeRunsInitAndUpdateCommands(t *testing.T) {
	type msg struct{ value int }
	program := Program[int, msg]{
		Init: func() (int, Cmd[msg]) {
			return 0, func(context.Context, Dispatch[msg]) {}
		},
		Update: func(model int, m msg) (int, Cmd[msg]) {
			if m.value < 0 {
				return model, func(_ context.Context, send Dispatch[msg]) { send(msg{value: 4}) }
			}
			return model + m.value, nil
		},
		View: func(model int, _ Dispatch[msg]) VNode { return Text(strconv.Itoa(model)) },
	}
	// Replace the init command with one that exercises asynchronous dispatch.
	program.Init = func() (int, Cmd[msg]) {
		return 0, func(_ context.Context, send Dispatch[msg]) { send(msg{value: 2}) }
	}
	r := newElmRuntime(program)
	t.Cleanup(r.close)
	changed := make(chan struct{}, 8)
	r.start(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	waitElmTestSignal(t, changed, "init command")
	if got := r.modelValue(); got != 2 {
		t.Fatalf("model after init command = %d, want 2", got)
	}
	r.Send(msg{value: -1})
	deadline := time.Now().Add(2 * time.Second)
	for r.modelValue() != 6 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := r.modelValue(); got != 6 {
		t.Fatalf("model after nested command = %d, want 6", got)
	}
}

func TestElmBatchRunsCommandsConcurrently(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	cmd := func(context.Context, Dispatch[int]) {
		started <- struct{}{}
		<-release
	}
	batch := Batch(cmd, nil, cmd)
	if batch == nil {
		t.Fatal("Batch with commands returned nil")
	}
	done := make(chan struct{})
	go func() {
		batch(context.Background(), func(int) {})
		close(done)
	}()
	waitElmTestSignal(t, started, "first batched command")
	waitElmTestSignal(t, started, "second batched command")
	close(release)
	waitElmTestSignal(t, done, "batched commands to finish")
	if got := Batch[int](nil, nil); got != nil {
		t.Fatalf("Batch of nil commands = %v, want nil", got)
	}
}

func TestElmRuntimeReconcilesSubscriptions(t *testing.T) {
	type msg struct{ enable bool }
	started := make(chan struct{}, 4)
	stopped := make(chan struct{}, 4)
	var starts atomic.Int32
	program := Program[bool, msg]{
		Init: func() (bool, Cmd[msg]) { return true, nil },
		Update: func(_ bool, m msg) (bool, Cmd[msg]) {
			return m.enable, nil
		},
		View: func(_ bool, _ Dispatch[msg]) VNode { return Text("test") },
		Subscriptions: func(enabled bool) []Subscription[msg] {
			if !enabled {
				return nil
			}
			return []Subscription[msg]{NewSubscription("test", func(ctx context.Context, _ Dispatch[msg]) {
				starts.Add(1)
				started <- struct{}{}
				<-ctx.Done()
				stopped <- struct{}{}
			})}
		},
	}
	r := newElmRuntime(program)
	t.Cleanup(r.close)
	r.start(nil)
	waitElmTestSignal(t, started, "initial subscription")

	// An unrelated update keeps the same keyed subscription alive.
	r.Send(msg{enable: true})
	if got := starts.Load(); got != 1 {
		t.Fatalf("subscription starts after unchanged key = %d, want 1", got)
	}
	r.Send(msg{enable: false})
	waitElmTestSignal(t, stopped, "removed subscription cancellation")
	r.Send(msg{enable: true})
	waitElmTestSignal(t, started, "replacement subscription")
	if got := starts.Load(); got != 2 {
		t.Fatalf("subscription starts after re-adding key = %d, want 2", got)
	}
}

func TestElmRuntimeCloseCancelsCommands(t *testing.T) {
	canceled := make(chan struct{})
	program := Program[int, elmTestMsg]{
		Init: func() (int, Cmd[elmTestMsg]) {
			return 0, func(ctx context.Context, _ Dispatch[elmTestMsg]) {
				<-ctx.Done()
				close(canceled)
			}
		},
		Update: func(model int, _ elmTestMsg) (int, Cmd[elmTestMsg]) { return model, nil },
		View:   func(int, Dispatch[elmTestMsg]) VNode { return Text("test") },
	}
	r := newElmRuntime(program)
	r.start(nil)
	r.close()
	waitElmTestSignal(t, canceled, "command cancellation")
	r.Send(1)
	if got := r.modelValue(); got != 0 {
		t.Fatalf("model after close = %d, want 0", got)
	}
}

func TestElmProgramValidatesRequiredFunctions(t *testing.T) {
	cases := []struct {
		name    string
		program Program[int, elmTestMsg]
		want    string
	}{
		{"init", Program[int, elmTestMsg]{}, "Init must not be nil"},
		{"update", Program[int, elmTestMsg]{Init: func() (int, Cmd[elmTestMsg]) { return 0, nil }}, "Update must not be nil"},
		{"view", Program[int, elmTestMsg]{
			Init:   func() (int, Cmd[elmTestMsg]) { return 0, nil },
			Update: func(model int, _ elmTestMsg) (int, Cmd[elmTestMsg]) { return model, nil },
		}, "View must not be nil"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := recover(); got == nil {
					t.Fatal("newElmRuntime did not panic")
				} else if !containsElmTestText(got, tc.want) {
					t.Fatalf("panic = %v, want it to contain %q", got, tc.want)
				}
			}()
			newElmRuntime(tc.program)
		})
	}
}

func containsElmTestText(value any, want string) bool {
	return strings.Contains(fmt.Sprint(value), want)
}
