//go:build js && wasm

package gust

// MountProgram mounts an Elm-style Program into the element selected by
// selector. It returns after the first render; commands and subscriptions
// continue to dispatch messages and schedule renders afterwards.
//
// A page has exactly one mounted root, just as with [Mount].
func MountProgram[Model, Msg any](selector string, program Program[Model, Msg]) {
	runtime := newElmRuntime(program)
	Mount(selector, runtime.view)
	runtime.start(func() { invalidateRoot() })
}

// RunProgram mounts a Program and blocks forever, leaving control to the
// browser. It is the Elm-style counterpart of [Run].
func RunProgram[Model, Msg any](selector string, program Program[Model, Msg]) {
	MountProgram(selector, program)
	select {}
}
