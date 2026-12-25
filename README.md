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
- **Trees.** `El`, `Text`, `Fragment`, `When` and `Map` build immutable trees
  of `VNode` values from plain Go code.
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
		return gust.El("div", nil,
			gust.El("button", gust.Props{"onclick": func() { count.Set(count.Get() + 1) }},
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

## Project layout

```text
gust/
├── signal.go, vnode.go, diff.go, render_js.go, doc.go   the framework
├── cmd/gust/         the dev server and build commands
├── internal/devtools what the commands are made of, with tests
└── examples/website  the demo site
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

gust.El("button", gust.Props{"class": "btn"}, gust.Text("Go"))
gust.Text("hello")
gust.Fragment(node, node)                // groups nodes without an element
gust.When(ok, node)                      // node, or nothing
gust.Map(items, func(item Item) gust.VNode { return row(item) })

gust.Run("#app", view)                   // mounts into <div id="app"> and blocks
gust.Mount("#app", view)                 // the same, returning after the first render
```

`gust.Props` accepts three kinds of entries:

- Attributes such as `class`, `href` or `aria-label`, with a string, bool or
  number value.
- The DOM properties `value`, `checked` and `disabled`.
- Handlers for `onclick`, `oninput`, `onchange`, `onsubmit`, `onkeydown` and
  `onkeyup`, taking `func(gust.Event)` or `func()`. An `Event` carries the
  `Type`, the target's `Value`, `Checked` and `Key`, and `PreventDefault`.

Keep these rules in mind:

- Create signals outside the render function, since they have to survive
  renders.
- Never set a signal during a render.
- A form's `onsubmit` handler must call `PreventDefault` to stop the browser
  from loading the form's action.
- `El` panics on an event key it does not support, or on a value of a type
  `Props` does not accept.

## Limitations in v0

- Trees are compared by position. There are no keys, so inserting at the top
  of a list updates every row after it.
- A page has one mounted root.
- Only the six event types above are handled.
- Elements are created with `createElement`, which does not support SVG.
- A panic in a render function or an event handler is not recovered.
- `Run` and `Mount` need a `GOOS=js GOARCH=wasm` build. Elsewhere `Signal.Set`
  does nothing.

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
