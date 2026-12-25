package gust

import (
	"context"
	"fmt"
	"sync"
)

// Dispatch sends a message to a running [Program]. It is safe to call from
// event handlers and from command or subscription goroutines.
type Dispatch[Msg any] func(Msg)

// Cmd is an effect produced by [Program.Init] or [Program.Update]. The
// runtime runs each non-nil command in its own goroutine. A command may send
// zero or more messages and should return when its context is canceled.
// The nil Cmd means no effect.
type Cmd[Msg any] func(context.Context, Dispatch[Msg])

// Batch combines commands into one command. The commands run concurrently
// and Batch returns after all of them return. Nil commands are ignored.
func Batch[Msg any](cmds ...Cmd[Msg]) Cmd[Msg] {
	flat := make([]Cmd[Msg], 0, len(cmds))
	for _, cmd := range cmds {
		if cmd != nil {
			flat = append(flat, cmd)
		}
	}
	switch len(flat) {
	case 0:
		return nil
	case 1:
		return flat[0]
	}
	return func(ctx context.Context, send Dispatch[Msg]) {
		var wg sync.WaitGroup
		wg.Add(len(flat))
		for _, cmd := range flat {
			go func(cmd Cmd[Msg]) {
				defer wg.Done()
				cmd(ctx, send)
			}(cmd)
		}
		wg.Wait()
	}
}

// Subscription is a long-running effect with a stable identity. The runtime
// starts a subscription when its Key first appears, keeps it running while
// the key remains present, and cancels it when the key disappears. Key must
// change when the subscription's configuration changes.
//
// Run should block until ctx is canceled. Messages sent after cancellation
// are ignored by the runtime.
type Subscription[Msg any] struct {
	Key string
	Run func(context.Context, Dispatch[Msg])
}

// NewSubscription constructs a keyed subscription.
func NewSubscription[Msg any](key string, run func(context.Context, Dispatch[Msg])) Subscription[Msg] {
	return Subscription[Msg]{Key: key, Run: run}
}

// Program describes an Elm-style application. Model is the single state
// value, Msg is the closed set of events that can change it, Update is the
// pure state transition, and View turns the current model into a VNode.
//
// Init returns the initial model and an optional command. Subscriptions is
// optional; when present it is called after initialization and after every
// update so the runtime can reconcile long-lived effects. View receives a
// Dispatch for event handlers, for example:
//
//	gust.Button(gust.Props{gust.OnClick(func() { send(MsgIncrement) })}, ...)
//
// Update and View should not mutate the model or call Send directly. Commands
// and subscriptions are the boundary for effects.
type Program[Model, Msg any] struct {
	Init          func() (Model, Cmd[Msg])
	Update        func(Model, Msg) (Model, Cmd[Msg])
	View          func(Model, Dispatch[Msg]) VNode
	Subscriptions func(Model) []Subscription[Msg]
}

// elmRuntime is the platform-neutral part of a mounted Program. The browser
// adapter in elm_js.go supplies rendering and invalidation; tests can drive
// the same runtime without a DOM.
type elmRuntime[Model, Msg any] struct {
	program Program[Model, Msg]
	initCmd Cmd[Msg]

	mu            sync.RWMutex
	model         Model
	ctx           context.Context
	cancel        context.CancelFunc
	invalidate    func()
	subscriptions map[string]elmSubscription
	started       bool
	closed        bool
	wg            sync.WaitGroup
}

type elmSubscription struct {
	cancel context.CancelFunc
}

func newElmRuntime[Model, Msg any](program Program[Model, Msg]) *elmRuntime[Model, Msg] {
	if program.Init == nil {
		panic("gust: Program: Init must not be nil")
	}
	if program.Update == nil {
		panic("gust: Program: Update must not be nil")
	}
	if program.View == nil {
		panic("gust: Program: View must not be nil")
	}
	model, initCmd := program.Init()
	ctx, cancel := context.WithCancel(context.Background())
	return &elmRuntime[Model, Msg]{
		program:       program,
		initCmd:       initCmd,
		model:         model,
		ctx:           ctx,
		cancel:        cancel,
		subscriptions: map[string]elmSubscription{},
	}
}

// start begins effects after the initial view has been mounted.
func (r *elmRuntime[Model, Msg]) start(invalidate func()) {
	func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.closed {
			panic("gust: Program: cannot start a closed runtime")
		}
		if r.started {
			panic("gust: Program: runtime started more than once")
		}
		r.started = true
		r.invalidate = invalidate
		r.syncSubscriptionsLocked()
	}()
	r.runCmd(r.initCmd)
}

// Send applies one message and schedules a render. The update and
// subscription reconciliation happen under the same lock, while commands and
// invalidation run outside it so synchronous effects cannot deadlock Send.
func (r *elmRuntime[Model, Msg]) Send(msg Msg) {
	var cmd Cmd[Msg]
	accepted := false
	func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.closed {
			return
		}
		next, nextCmd := r.program.Update(r.model, msg)
		r.model = next
		cmd = nextCmd
		accepted = true
		if r.started {
			r.syncSubscriptionsLocked()
		}
	}()
	if !accepted {
		return
	}
	r.notify()
	r.runCmd(cmd)
}

func (r *elmRuntime[Model, Msg]) modelValue() Model {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.model
}

func (r *elmRuntime[Model, Msg]) view() VNode {
	return r.program.View(r.modelValue(), r.Send)
}

func (r *elmRuntime[Model, Msg]) notify() {
	r.mu.RLock()
	invalidate := r.invalidate
	closed := r.closed
	r.mu.RUnlock()
	if invalidate != nil && !closed {
		invalidate()
	}
}

func (r *elmRuntime[Model, Msg]) runCmd(cmd Cmd[Msg]) {
	if cmd == nil {
		return
	}
	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return
	}
	ctx := r.ctx
	r.wg.Add(1)
	r.mu.RUnlock()
	go func() {
		defer r.wg.Done()
		cmd(ctx, r.Send)
	}()
}

// syncSubscriptionsLocked reconciles the desired subscriptions with the
// running ones. r.mu must be held for writing.
func (r *elmRuntime[Model, Msg]) syncSubscriptionsLocked() {
	var desired []Subscription[Msg]
	if r.program.Subscriptions != nil {
		desired = r.program.Subscriptions(r.model)
	}
	seen := make(map[string]struct{}, len(desired))
	for _, sub := range desired {
		if sub.Key == "" {
			panic("gust: Program: subscription Key must not be empty")
		}
		if sub.Run == nil {
			panic(fmt.Sprintf("gust: Program: subscription %q has a nil Run function", sub.Key))
		}
		if _, exists := seen[sub.Key]; exists {
			panic(fmt.Sprintf("gust: Program: duplicate subscription Key %q", sub.Key))
		}
		seen[sub.Key] = struct{}{}
	}

	for key, running := range r.subscriptions {
		if _, keep := seen[key]; !keep {
			running.cancel()
			delete(r.subscriptions, key)
		}
	}
	for _, sub := range desired {
		if _, running := r.subscriptions[sub.Key]; running {
			continue
		}
		ctx, cancel := context.WithCancel(r.ctx)
		r.subscriptions[sub.Key] = elmSubscription{cancel: cancel}
		r.wg.Add(1)
		go r.runSubscription(sub, ctx)
	}
}

func (r *elmRuntime[Model, Msg]) runSubscription(sub Subscription[Msg], ctx context.Context) {
	defer r.wg.Done()
	send := func(msg Msg) {
		if ctx.Err() == nil {
			r.Send(msg)
		}
	}
	sub.Run(ctx, send)
}

// close cancels all effects and waits for commands and subscriptions that
// honor their contexts to return.
func (r *elmRuntime[Model, Msg]) close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	r.cancel()
	for key, sub := range r.subscriptions {
		sub.cancel()
		delete(r.subscriptions, key)
	}
	r.mu.Unlock()
	r.wg.Wait()
}
