// Package gust is a reactive frontend framework for Go that runs in the
// browser as WebAssembly (build with GOOS=js GOARCH=wasm).
//
// A component is a plain function returning a tree of [VNode] values built
// with typed constructors such as [Div] and [Button], plus [Text], [Fragment],
// [When] and [Map]. [Run] mounts such a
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
//			return gust.Div(nil,
//				gust.Button(gust.Props{gust.OnClick(func() { count.Set(count.Get() + 1) })},
//					gust.Text("+1"),
//				),
//				gust.Text(strconv.Itoa(count.Get())),
//			)
//		})
//	}
//
// # Elements
//
// Static HTML uses typed element constructors such as [Div], [Button] and
// [Input]. Props uses typed property constructors such as [Class], [Value]
// and [OnClick]; [Attr] supports custom ARIA and data attributes. Use [El] for
// dynamic or uncommon tag names.
//
// # Styling
//
// [CSSStyle] has typed fields for common layout, flex/grid, typography, color,
// border, and visual declarations; not every CSS property has a field. Build
// it inside the view when values depend on signals so dynamic values are
// serialized on each render. Empty fields are omitted, and serialization is
// deterministic and produces an inline style attribute.
//
//	gust.Div(gust.Props{
//		gust.Style(gust.CSSStyle{
//			Display:    "flex",
//			Gap:        gust.Px(12),
//			Padding:    gust.Px(24),
//			Background: "#fff",
//		}),
//	}, gust.Text("Styled entirely in Go"))
//
// [Px], [Rem], [EmUnit] and [Percent] accept int, int64 or float64 and return CSS
// unit strings. Use [Style] with a raw string, such as Style("color: red"),
// for uncommon properties or complete custom declarations. Inline styles need
// no CSS file; existing style.css files remain supported. [CSSStyle] and [Style]
// serialize inline declarations only; they do not make Gust a general CSS
// parser or stylesheet generator. See examples/styled for an app that uses
// init-time class registration without a stylesheet.
//
// ## Init-time class registration
//
// Use [RegisterClass] in an init function to register reusable named classes
// before mounting. It accepts either a [CSSStyle] or a raw declaration string:
//
//	func init() {
//		gust.RegisterClass("card", gust.CSSStyle{
//			Padding:      gust.Px(24),
//			Background:   "#fff",
//			BorderRadius: gust.Px(12),
//		})
//		gust.RegisterClass("muted", "color:#5d6b82;")
//	}
//
//	// Later, in a view:
//	gust.Div(gust.Props{gust.Class("card")}, gust.Text("Registered class"))
//
// DOM installation is deferred until mount: Gust creates or updates a
// <style data-gust-classes> element in document.head (or documentElement if
// head is absent), with class rules sorted by name. Signal [Mount] and Elm
// [MountProgram] share this behavior. Register before mounting; registration
// after mounting panics. Names must be single ASCII identifiers starting with
// a letter or underscore and containing only letters, digits, hyphens, or
// underscores. Empty or invalid names, empty declarations, and duplicates
// panic.
//
// [RegisterClass] generates named class rules only, not arbitrary selectors,
// pseudo-classes, media queries, or global styles. Raw declaration strings are
// supported for uncommon properties or complete custom declarations.
//
// # Elm architecture
//
// [Program] provides an alternative to direct signal writes: a single Model,
// a closed Msg type, a pure Update transition, and a View that dispatches
// messages. [RunProgram] and [MountProgram] mount that program using the same
// VNode differ as [Run] and [Mount].
//
// Init and Update return an optional [Cmd]. Commands run asynchronously with
// a context and report results through [Dispatch]. [Batch] combines commands.
// The optional Subscriptions function returns keyed [Subscription] values;
// the runtime starts new keys, preserves unchanged keys, and cancels removed
// keys. [HTTP] implements request/response commands and [SSE] implements a
// reconnecting server-sent event subscription. Effects must honor context
// cancellation, and models should be treated as immutable values.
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
//   - [Mount], [Run], [MountProgram] and [RunProgram] exist only in js/wasm
//     builds. [Signal.Set] is a harmless no-op elsewhere.
//   - SSE requires a streaming HTTP transport and a backend that permits the
//     page's origin; long-lived streams must not have a server write timeout.
package gust
