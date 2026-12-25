package gust

// Signal is a piece of reactive state. Any Set, on any signal, schedules one
// render of the mounted root on the next animation frame, and the DOM is
// then updated to match. gust does not track which signals a render reads.
//
// Signals must be created outside the render function, typically as package
// variables, so that they survive renders. Set always schedules a render,
// even when the new value equals the old one. Signals are not safe for
// concurrent use.
type Signal[T any] struct {
	value T
}

// NewSignal returns a signal holding initial.
func NewSignal[T any](initial T) *Signal[T] {
	return &Signal[T]{value: initial}
}

// Get returns the current value. Reading a signal does not subscribe
// anything to it.
func (s *Signal[T]) Get() T {
	return s.value
}

// Set stores v and schedules a render of the mounted root on the next
// animation frame.
func (s *Signal[T]) Set(v T) {
	s.value = v
	invalidateRoot()
}

// Update stores fn(current) and schedules a render of the mounted root on
// the next animation frame.
func (s *Signal[T]) Update(fn func(T) T) {
	s.Set(fn(s.value))
}

// invalidateRoot is what Set runs to schedule a render. The js/wasm runtime
// replaces it with its scheduler when a root is mounted; in builds without
// a DOM it does nothing.
var invalidateRoot = func() {}
