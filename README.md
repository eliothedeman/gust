# Gust

A reactive frontend framework in Go that runs in the browser as WebAssembly.
Describe the page as a function, hold state in typed signals, and ship one
`main.wasm`. No npm, no bundler, no JavaScript build chain.

Gust is a single Go package plus a small command line tool. The framework has
no third-party imports. The CLI is built on
[quack](https://github.com/eliothedeman/quack), and the tests assert with
[check](https://github.com/eliothedeman/check).

## What v0 does

- **Signals.** A `Signal[T]` holds state. Setting one schedules a single
  render on the next animation frame, however many signals change before it.
- **Trees.** Typed element and property constructors such as `Div`, `Button`,
  and `Class`, plus `Text`, `Fragment`, `When` and `Map`, build immutable trees
  of `VNode` values from plain Go code. `El` remains available for dynamic or
  uncommon tags.
- **Diffing.** Each render compares the new tree with the previous one and
  applies only the differences to the DOM.
- **Events.** Six event types are handled by one listener per type on the
  mount container.
- **Dev server.** `gust dev` rebuilds on Go edits and reloads open tabs.
- **Static build.** `gust build` writes a self-contained site.

## Quickstart

You need Go 1.27.5 or newer and a browser with WebAssembly.

```sh
go run ./cmd/gust dev -dir examples/website -title "Gust — reactive Go, all the way to the browser"
```

Open the address the command prints, `http://localhost:8080` by default. The
demo site has a counter and a todo list to click through.

## Live editing

`gust dev` compiles your app, serves its directory and watches for changes:

```text
gust: building examples/website
gust: build finished in 100ms
gust: serving http://localhost:8080
gust: watching . for Go sources and examples/website for everything else
gust: building examples/website
gust: build finished in 172ms
gust: reloading pages: examples/website/main.go
```

- Editing any `.go` file in the module, the framework included, rebuilds the
  app.
- Editing any other file in the app directory, such as HTML, CSS or JavaScript,
  reloads open tabs without a rebuild.
- While a build runs, the page shows a small `Rebuilding…` badge.
- If a build fails, the page shows the compiler's output in a full-screen
  overlay and keeps running the last good build. The overlay goes away when a
  build succeeds.

`gust dev` writes `main.wasm` and `wasm_exec.js` into `<appdir>/.gust/`. When
the app has no `index.html` or `boot.js`, the generated page shell is served
from memory and never written into the app directory. The server never serves
hidden files and directories, anything in a `dist` directory, Go source files
or editor scratch files.

To use another port:

```sh
go run ./cmd/gust dev -dir examples/website -addr 127.0.0.1:9000
```

Stop the server with Ctrl-C.

## Build and serve

```sh
go run ./cmd/gust build -dir examples/website -title "Gust — reactive Go, all the way to the browser"
cd examples/website/dist && python3 -m http.server 8000
```

`gust build` writes the app's files together with `main.wasm`, `wasm_exec.js`
and, when the app does not have them, the generated `index.html` and `boot.js`
to `<appdir>/dist`: six files for the demo site. Serve that directory with any
static file server. Pass `-out` to write somewhere else. Every build refreshes
the app's assets and the generated shell; unrelated files already in that
directory are left alone.

`-title` sets the generated page's title, defaulting to the app directory's
name. `-mount` sets the id selector of the element the app mounts into,
defaulting to `#app`. Both `dev` and `build` accept them. The generated shell
links `style.css` and `favicon.svg` when the app directory has those files.

## A minimal app

An app is a Go `main` package in one directory. Gust generates the page shell,
so `index.html` and `boot.js` are optional: put either file in the app
directory to override the generated one. The generated `boot.js` starts the
module it finds in `[data-gust-root]` or `#app`, so an app-supplied
`index.html` used with it must keep one of those hooks (the generated page
always has `data-gust-root`). `go get` cannot resolve Gust yet, so point a
`replace` directive at your checkout.

`go.mod`:

```text
module hello

go 1.27.5

require github.com/eliothedeman/gust v0.0.0

replace github.com/eliothedeman/gust => ../gust
```

`main.go`:

```go
//go:build js && wasm

package main

import (
	"strconv"

	"github.com/eliothedeman/gust"
)

var count = gust.NewSignal(0)

func main() {
	gust.Run("#app", func() gust.VNode {
		return gust.Div(nil,
			gust.Button(gust.Props{gust.OnClick(func() { count.Set(count.Get() + 1) })},
				gust.Text("+1"),
			),
			gust.Text(strconv.Itoa(count.Get())),
		)
	})
}
```

The generated shell provides the `#app` container and a boot script that
loads `wasm_exec.js` and `main.wasm`. The `wasm_exec.js` next to `main.wasm`
comes from the Go toolchain that compiles the app. Set `GUST_WASM_EXEC` to use
a different copy.

From the Gust checkout, run the app with:

```sh
go mod tidy -C ../hello
go run ./cmd/gust dev -dir ../hello
```

If the app lives in a module that is also built natively, add an empty
`main` for other platforms as `examples/website/stub_native.go` does.

Static HTML uses typed constructors such as `Div`, `Button`, and `Input`.
They accept the same `Props` and children as `El`; use `El(tag, ...)` for
dynamic or uncommon tags.

## Styling

Use `CSSStyle` for typed inline declarations in `Props`:

```go
gust.Div(gust.Props{
	gust.Style(gust.CSSStyle{
		Display:    "flex",
		Gap:        gust.Px(12),
		Padding:    gust.Px(24),
		Background: "#fff",
	}),
}, gust.Text("Styled entirely in Go"))
```

`CSSStyle` has typed fields for common layout, flex/grid, typography, color,
border, and visual declarations; not every CSS property has a field. Build it
inside the view when values depend on signals so dynamic values are serialized
on each render. Empty fields are omitted, and serialization is deterministic
and produces an inline `style` attribute.

`Px`, `Rem`, `EmUnit`, and `Percent` accept `int`, `int64`, or `float64` and return
CSS unit strings. Use raw `Style("color: red")` for uncommon properties or
complete custom declarations. Inline styles need no CSS file; existing
`style.css` files remain supported. `CSSStyle` and `Style` serialize inline
declarations only; they do not make Gust a general CSS parser or stylesheet
generator. See `examples/styled` for an app that uses init-time class registration
without a stylesheet.

### Init-time class registration

Use `RegisterClass` in an `init` function to register reusable named classes
before mounting. It accepts either a `CSSStyle` or a raw declaration string:

```go
func init() {
	gust.RegisterClass("card", gust.CSSStyle{
		Padding:      gust.Px(24),
		Background:   "#fff",
		BorderRadius: gust.Px(12),
	})
	gust.RegisterClass("muted", "color:#5d6b82;")
}

// Later, in a view:
gust.Div(gust.Props{gust.Class("card")}, gust.Text("Registered class"))
```

DOM installation is deferred until mount: Gust creates or updates a
`<style data-gust-classes>` element in `document.head` (or `documentElement`
if `head` is absent), with class rules sorted by name. Signal `Mount` and Elm
`MountProgram` share this behavior. Register before mounting; registration
after mounting panics. Names must be single ASCII identifiers starting with a
letter or underscore and containing only letters, digits, hyphens, or
underscores. Empty or invalid names, empty declarations, and duplicates panic.

`RegisterClass` generates named class rules only, not arbitrary selectors,
pseudo-classes, media queries, or global styles. Raw declaration strings are
supported for uncommon properties or complete custom declarations.

## Elm architecture

For applications that prefer a single state transition function, `Program`
adds the Elm architecture without replacing signals or the VNode renderer:

```go
type Model struct{ Count int }
type Msg int
const increment Msg = iota

gust.RunProgram("#app", gust.Program[Model, Msg]{
	Init: func() (Model, gust.Cmd[Msg]) { return Model{}, nil },
	Update: func(model Model, msg Msg) (Model, gust.Cmd[Msg]) {
		if msg == increment { model.Count++ }
		return model, nil // nil means no effect
	},
	View: func(model Model, send gust.Dispatch[Msg]) gust.VNode {
		return gust.Button(gust.Props{
			gust.OnClick(func() { send(increment) }),
		}, gust.Text(strconv.Itoa(model.Count)))
	},
})
```

`Init` returns the initial model and an optional `Cmd`. `Update` returns the
next model and an optional command; `View` receives the model and a `Dispatch`
for typed messages. Commands run with a context and may send asynchronous
results. `Batch` combines commands. `Subscriptions` returns keyed, long-lived
effects: unchanged keys stay connected, removed keys are canceled, and new
keys are started. `HTTP` provides buffered request/response commands and
`SSE` provides a reconnecting `text/event-stream` subscription with event,
status, and error callbacks. Both honor cancellation.

### Five ELM examples

The examples increase in complexity and are ordinary packages in this module:

| Example | What it demonstrates | Backend command (separate terminal) |
| --- | --- | --- |
| `examples/elm-counter` | Model, typed messages, pure update, step validation | None |
| `examples/elm-todos` | Controlled forms, immutable lists, IDs, filters | None |
| `examples/elm-http` | GET/POST commands, JSON, loading and error states | `go run ./examples/elm-http/server` (port 8081) |
| `examples/elm-sse` | Keyed SSE subscription, named events, heartbeats, reconnect status | `go run ./examples/elm-sse/server` (port 8082) |
| `examples/elm-chat` | HTTP history + POST + live SSE, ID deduplication and ordering | `go run ./examples/elm-chat/server` (port 8083) |

Run a frontend from the repository root, for example:

```sh
go run ./cmd/gust dev -dir examples/elm-chat
```

The networked examples use `127.0.0.1` ports 8081–8083 and enable CORS on
their backends. Start the matching backend before opening the frontend. The
SSE servers intentionally have no write timeout; a static `gust build` still
needs a separately hosted backend.

## Project layout

```text
gust/
├── signal.go, vnode.go, diff.go, render_js.go, doc.go   the framework
├── html.go             typed constructors for static HTML elements
├── style.go             typed inline styles and CSS unit helpers
├── class.go             init-time named class registration
├── elm.go, elm_js.go   the Elm runtime and browser adapter
├── http.go, sse.go     HTTP commands and SSE subscriptions
├── cmd/gust/         the dev server and build commands
├── internal/devtools what the commands are made of, with tests
├── examples/website  the original signal-based demo site
├── examples/styled   init-registered classes and inline styles, no stylesheet
└── examples/elm-*    five ELM examples, including three backends
```

An app directory looks like this:

```text
hello/
├── go.mod
├── main.go       the app
├── style.css     any other assets
└── .gust/        main.wasm and wasm_exec.js, written by gust dev
```

Add `index.html` or `boot.js` here to override the generated shell. A
`style.css` and `favicon.svg` in the app directory are linked automatically.

## API summary

```go
count := gust.NewSignal(0)              // *Signal[int]
count.Get()                             // 0
count.Set(1)                            // schedules a render
count.Update(func(n int) int { return n + 1 })

gust.Button(gust.Props{gust.Class("btn")}, gust.Text("Go"))
gust.El(tag, props, children...)          // dynamic or uncommon tags
gust.Style(gust.CSSStyle{Display: "flex", Gap: gust.Px(12)}) // typed inline style
gust.Style("color: red")                                      // raw declarations
gust.Text("hello")
gust.Fragment(node, node)                // groups nodes without an element
gust.When(ok, node)                      // node, or nothing
gust.Map(items, func(item Item) gust.VNode { return row(item) })

gust.Run("#app", view)                   // mounts into <div id="app"> and blocks
gust.Mount("#app", view)                 // the same, returning after the first render
gust.RunProgram("#app", program)          // Elm Model/Msg/Update/View; blocks
gust.MountProgram("#app", program)        // the Elm version, returning after render
gust.HTTP[Msg](request, decode, onError) // one asynchronous HTTP command
gust.SSE[Msg](key, url, handlers)        // one keyed, reconnecting event stream
```

`gust.Props` is a collection of typed `Property` values, built with
constructors rather than string-keyed map entries:

- Common attributes use constructors such as `Class("btn")`, `Href("/docs")`,
  and `AriaLabel("Close")`. `Attr("data-id", 7)` handles custom ARIA and data
  names; attribute values accept strings, bools, ints, int64s, and float64s.
- `Value("text")`, `Checked(true)`, and `Disabled(false)` construct controlled
  DOM properties. Presence is explicit: `Value("")` is not the same as an
  omitted `Value`.
- `OnClick`, `OnInput`, `OnChange`, `OnSubmit`, `OnKeyDown`, and `OnKeyUp`
  accept either `func()` or `func(gust.Event)`. An `Event` carries the `Type`,
  the target's `Value`, `Checked` and `Key`, and `PreventDefault`.

For example: `gust.Props{gust.Class("btn"), gust.OnClick(func() { save() })}`.
Nil and empty `Props` manage no properties. Duplicate property names panic.

Keep these rules in mind:

- Create signals outside the render function, since they have to survive
  renders.
- Never set a signal during a render.
- A form's `onsubmit` handler must call `PreventDefault` to stop the browser
  from loading the form's action.
- `El` and the typed constructors panic on an event key they do not support,
  or on a value of a type `Props` does not accept.

## Limitations in v0

- Trees are compared by position. There are no keys, so inserting at the top
  of a list updates every row after it.
- A page has one mounted root.
- Only the six event types above are handled.
- Elements are created with `createElement`, which does not support SVG.
- A panic in a render function or an event handler is not recovered.
- `Run`, `Mount`, `RunProgram` and `MountProgram` need a `GOOS=js GOARCH=wasm`
  build. Elsewhere `Signal.Set` does nothing.
- SSE uses Go's streaming HTTP transport. Backends on another origin must
  allow CORS, and streaming servers must not apply a write timeout.

## Tests and checks

```sh
gofmt -l .
go vet ./...
go test ./...
GOOS=js GOARCH=wasm go build ./...
GOOS=js GOARCH=wasm go vet ./...
```

`go test ./...` compiles a small WebAssembly app to exercise the dev server.
Skip those tests with `go test -short ./...`.
