// Package gust is a reactive frontend framework for Go that runs in the
// browser as WebAssembly (build with GOOS=js GOARCH=wasm).
//
// A component is a plain function returning a tree of [VNode] values built
// with [El], [Text], [Fragment], [When] and [Map]. [Run] mounts such a
// function into an element of the page and blocks. Whenever a [Signal] is
// set the root is rendered again; the new tree is compared with the previous
// one and only the differences are applied to the DOM.
//
//	package main
//
//	import (
//		"strconv"
//
//		"github.com/eliothedeman/gust"
//	)
//
//	var count = gust.NewSignal(0)
//
//	func main() {
//		gust.Run("#app", func() gust.VNode {
//			return gust.El("div", nil,
//				gust.El("button", gust.Props{"onclick": func() { count.Set(count.Get() + 1) }},
//					gust.Text("+1"),
//				),
//				gust.Text(strconv.Itoa(count.Get())),
//			)
//		})
//	}
//
// # State
//
// Create signals outside the render function, typically as package
// variables, so that they survive renders. [Signal.Set] schedules one render
// on the next animation frame, however many signals are set in the meantime.
// Set always schedules a render, even when the value did not change, and
// signals must not be set during a render.
//
// # Trees
//
// Fragments hold nodes without adding an element: a fragment used as a child
// or as the root of a rendered tree is replaced by its children. The zero
// [VNode], which [When] returns for a false condition, renders nothing.
//
// Trees are compared by position, not by identity. Children line up in
// order; a child is replaced when its kind or tag differs, old children
// beyond the end of the new list are removed and new children beyond the
// end of the old list are appended. A list whose first item is inserted is
// therefore updated everywhere after that item.
//
// # Events
//
// Events raised inside the mount container are handled by one listener per
// event type on the container, not one per element. An event calls the
// handler of its target, or of the nearest ancestor that has one for that
// event type, and nothing else.
// Handlers are rebound on every render, so a handler created inside the
// render function always sees the state of the latest render.
//
// A form's "onsubmit" handler must call [Event.PreventDefault] to stop the
// browser from loading the form's action. A panic in a render function or
// an event handler is not recovered: it ends the program.
//
// # Mounting
//
// A page has exactly one mounted root. Mounting empties the container
// element; [Mount] returns after the first render and [Run] never returns.
// The gust command generates a page shell with the container, so an app
// directory needs only Go sources; an index.html or boot.js in the app
// directory overrides the generated file.
//
// # Limitations in v0
//
//   - The six event types listed by [Props] are the only ones handled.
//   - Elements are created with createElement, which does not support SVG
//     or MathML.
//   - [Mount] and [Run] exist only in js/wasm builds. [Signal.Set] is a
//     harmless no-op elsewhere.
package gust
