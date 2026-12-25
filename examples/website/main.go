//go:build js && wasm

// Command website is the public demo site for Gust. It is a single mounted
// Go tree: the counter, the todo list and every section below are values
// returned from one render function.
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/eliothedeman/gust"
)

// todo is one row of the demo list.
type todo struct {
	id   int
	text string
	done bool
}

// site holds the state of the page. Every signal is created once in main,
// outside the render function, and every write installs a fresh value.
type site struct {
	count  *gust.Signal[int]
	step   *gust.Signal[int]
	draft  *gust.Signal[string]
	filter *gust.Signal[string]
	todos  *gust.Signal[[]todo]
	nextID int
}

func main() {
	s := &site{
		count:  gust.NewSignal(0),
		step:   gust.NewSignal(1),
		draft:  gust.NewSignal(""),
		filter: gust.NewSignal("all"),
		todos: gust.NewSignal([]todo{
			{id: 1, text: "Sketch the hero and the wind mark", done: false},
			{id: 2, text: "Wire the counter to a signal", done: true},
			{id: 3, text: "Add todos without a single dependency", done: false},
			{id: 4, text: "Run gust dev and watch the page reload", done: false},
			{id: 5, text: "Ship the wasm build", done: false},
		}),
		nextID: 6,
	}
	gust.Run("#app", s.view)
}

// view is the whole page.
func (s *site) view() gust.VNode {
	return gust.Fragment(
		gust.A(gust.Props{gust.Class("skip-link"), gust.Href("#main")},
			gust.Text("Skip to content"),
		),
		s.header(),
		gust.Main(gust.Props{gust.ID("main")},
			s.hero(),
			s.features(),
			s.demos(),
			s.devLoop(),
			s.api(),
		),
		s.footer(),
	)
}

func (s *site) header() gust.VNode {
	return gust.Header(gust.Props{gust.Class("site-header"), gust.ID("top")},
		gust.Div(gust.Props{gust.Class("wrap header-inner")},
			gust.A(gust.Props{gust.Class("brand"), gust.Href("#top"), gust.AriaLabel("Gust, back to top")},
				windMark("wind-mark"),
				gust.Span(gust.Props{gust.Class("brand-name")}, gust.Text("gust")),
				gust.Span(gust.Props{gust.Class("brand-tag")}, gust.Text("go → wasm")),
			),
			gust.Nav(gust.Props{gust.Class("site-nav"), gust.AriaLabel("Primary")},
				navLink("#demos", "Demos"),
				navLink("#dev-loop", "Dev loop"),
				navLink("#api", "Source / API"),
				gust.A(gust.Props{gust.Class("nav-cta"), gust.Href("#demos")},
					gust.Text("Run the demos"),
				),
			),
		),
	)
}

func (s *site) hero() gust.VNode {
	return gust.Section(gust.Props{gust.Class("hero"), gust.AriaLabelledBy("hero-title")},
		gust.Div(gust.Props{gust.Class("wrap hero-grid")},
			gust.Div(gust.Props{gust.Class("hero-copy")},
				gust.P(gust.Props{gust.Class("eyebrow")},
					gust.Text("Go → WebAssembly, minus the ceremony"),
				),
				gust.H1(gust.Props{gust.ID("hero-title")},
					gust.Text("Go all the way to the "),
					gust.Em(nil, gust.Text("browser")),
					gust.Text("."),
				),
				gust.P(gust.Props{gust.Class("lede")},
					gust.Text("Gust is a tiny reactive UI framework written in plain Go. "+
						"Describe the page as a function, hold state in typed signals, and ship "+
						"one WebAssembly module. No npm, no bundler, no JavaScript build chain."),
				),
				gust.Div(gust.Props{gust.Class("hero-actions")},
					gust.A(gust.Props{gust.Class("btn btn--primary"), gust.Href("#demos")},
						gust.Text("Try the live demos"),
					),
					gust.A(gust.Props{gust.Class("btn btn--ghost"), gust.Href("#dev-loop")},
						gust.Text("See the dev loop"),
					),
				),
				gust.Ul(gust.Props{gust.Class("hero-facts")},
					gust.Li(nil, gust.Text("stdlib-only core")),
					gust.Li(nil, gust.Text("no npm, no bundler")),
					gust.Li(nil, gust.Text("one WebAssembly module")),
				),
			),
			heroCode(),
		),
	)
}

func heroCode() gust.VNode {
	return codeCard("counter.go", "The counter below is this exact shape: state outside, a view function inside.",
		codeLine(kw("package"), gust.Text(" main")),
		codeLine(),
		codeLine(kw("import"), gust.Text(" (")),
		codeLine(gust.Text("    "), tok("tok-str", `"strconv"`)),
		codeLine(),
		codeLine(gust.Text("    "), tok("tok-str", `"github.com/eliothedeman/gust"`)),
		codeLine(gust.Text(")")),
		codeLine(),
		codeLine(kw("var"), gust.Text(" count = "), pkg("gust"), gust.Text("."), fn("NewSignal"), gust.Text("("), num("0"), gust.Text(")")),
		codeLine(),
		codeLine(kw("func"), gust.Text(" "), fn("main"), gust.Text("() {")),
		codeLine(gust.Text("    "), pkg("gust"), gust.Text("."), fn("Run"), gust.Text(`("#app", `), kw("func"), gust.Text("() "), pkg("gust"), gust.Text("."), typ("VNode"), gust.Text(" {")),
		codeLine(gust.Text("        "), kw("return"), gust.Text(" "), pkg("gust"), gust.Text("."), fn("Fragment"), gust.Text("(")),
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("Button"), gust.Text("("), pkg("gust"), gust.Text("."), typ("Props"), gust.Text("{")),
		codeLine(gust.Text("                "), pkg("gust"), gust.Text("."), fn("OnClick"), gust.Text("("), kw("func"), gust.Text("() {")),
		codeLine(gust.Text("                    "), gust.Text("count."), fn("Update"), gust.Text("("), kw("func"), gust.Text("(n "), typ("int"), gust.Text(") "), typ("int"), gust.Text(" { "), kw("return"), gust.Text(" n + "), num("1"), gust.Text(" })")),
		codeLine(gust.Text("                "), gust.Text("}),")),
		codeLine(gust.Text("            "), gust.Text("}, "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("("), tok("tok-str", `"+1"`), gust.Text(")),")),
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("(strconv."), fn("Itoa"), gust.Text("(count."), fn("Get"), gust.Text("())),")),
		codeLine(gust.Text("        )")),
		codeLine(gust.Text("    })")),
		codeLine(gust.Text("}")),
	)
}

func (s *site) features() gust.VNode {
	return gust.Section(gust.Props{gust.Class("features"), gust.AriaLabelledBy("features-title")},
		gust.Div(gust.Props{gust.Class("wrap")},
			sectionHead("Why it feels light", "features-title", "A framework you can hold in your head.",
				"Small enough to read in an afternoon, typed enough to lean on, and quiet enough to stay out of the way."),
			gust.Div(gust.Props{gust.Class("feature-grid")},
				feature("01", "Plain Go components", "A component is a function returning a VNode. No template language, no lifecycle maze: just Go values you can compose, wrap and test."),
				feature("02", "Generic signals", "NewSignal[T] holds state. Get reads it, Set schedules exactly one animation frame, and the mounted root renders again from the top."),
				feature("03", "Built for wasm", "Run mounts a single root. The runtime diffs the fresh tree against the old one and patches only the nodes that changed."),
				feature("04", "Tiny by design", "The framework package imports the standard library only. gust generates the page shell, and wasm_exec.js boots your module."),
			),
		),
	)
}

func (s *site) demos() gust.VNode {
	return gust.Section(gust.Props{gust.Class("demos"), gust.ID("demos"), gust.AriaLabelledBy("demos-title")},
		gust.Div(gust.Props{gust.Class("wrap")},
			sectionHead("Live demos", "demos-title", "Every pixel below is Go.",
				"Click, type, filter. These controls are wired to generics and plain slices; the JavaScript on this page only loads the module."),
			gust.Div(gust.Props{gust.Class("demo-grid")},
				s.counterDemo(),
				s.todoDemo(),
			),
			gust.P(gust.Props{gust.Class("demo-foot")},
				gust.Text("Both demos share one render pass: signals invalidate the root, the tree is diffed by position, and the DOM follows."),
			),
		),
	)
}

func (s *site) counterDemo() gust.VNode {
	n := s.count.Get()
	step := s.step.Get()
	return gust.Article(gust.Props{gust.Class("demo-card"), gust.ID("counter-demo"), gust.AriaLabelledBy("counter-title")},
		gust.Div(gust.Props{gust.Class("demo-head")},
			gust.Div(gust.Props{gust.Class("demo-heading")},
				gust.P(gust.Props{gust.Class("demo-kicker")}, gust.Text("Signal + event")),
				gust.H3(gust.Props{gust.ID("counter-title")}, gust.Text("Counter")),
			),
			liveBadge(),
		),
		gust.Div(gust.Props{gust.Class("counter-readout")},
			gust.Span(gust.Props{gust.Class("counter-value"), gust.ID("counter-value")}, gust.Text(strconv.Itoa(n))),
			gust.Span(gust.Props{gust.Class("counter-unit")}, gust.Text("on the dial")),
		),
		gust.P(gust.Props{gust.Class("counter-status"), gust.ID("counter-status"), gust.AriaLive("polite")}, gust.Text(counterStatus(n))),
		gust.Div(gust.Props{gust.Class("counter-controls")},
			gust.Button(gust.Props{
				gust.Class("btn btn--square btn--soft"),
				gust.ID("counter-decrement"),
				gust.Type("button"),
				gust.AriaLabel("Decrease by " + strconv.Itoa(step)),
				gust.OnClick(func() { s.count.Update(func(v int) int { return v - s.step.Get() }) }),
			}, gust.Text("−")),
			gust.Button(gust.Props{
				gust.Class("btn btn--reset"),
				gust.ID("counter-reset"),
				gust.Type("button"),
				gust.Disabled(n == 0),
				gust.OnClick(func() { s.count.Set(0) }),
			}, gust.Text("Reset")),
			gust.Button(gust.Props{
				gust.Class("btn btn--primary btn--square"),
				gust.ID("counter-increment"),
				gust.Type("button"),
				gust.AriaLabel("Increase by " + strconv.Itoa(step)),
				gust.OnClick(func() { s.count.Update(func(v int) int { return v + s.step.Get() }) }),
			}, gust.Text("+")),
		),
		gust.Div(gust.Props{gust.Class("step-row")},
			gust.Span(gust.Props{gust.Class("step-label"), gust.ID("step-label")}, gust.Text("Step")),
			gust.Div(gust.Props{gust.Class("step-group"), gust.Role("group"), gust.AriaLabelledBy("step-label")},
				stepButton(s, 1),
				stepButton(s, 5),
				stepButton(s, 10),
			),
			gust.Span(gust.Props{gust.Class("step-hint")}, gust.Text("per click")),
		),
	)
}

func stepButton(s *site, value int) gust.VNode {
	active := s.step.Get() == value
	class := "step"
	if active {
		class += " is-active"
	}
	return gust.Button(gust.Props{
		gust.Class(class),
		gust.Type("button"),
		gust.ID("counter-step-" + strconv.Itoa(value)),
		gust.AriaPressed(strconv.FormatBool(active)),
		gust.OnClick(func() { s.step.Set(value) }),
	}, gust.Text(strconv.Itoa(value)))
}

func counterStatus(n int) string {
	switch {
	case n == 0:
		return "At rest. The air is perfectly still."
	case n < 0:
		return fmt.Sprintf("Downwind: %d below the start. The needle is asking questions.", -n)
	case n < 10:
		return "A light breeze. Keep tapping."
	case n < 50:
		return "A steady gust. The needle is climbing."
	default:
		return "Full gale. Maybe ease off the button."
	}
}

func (s *site) todoDemo() gust.VNode {
	all := s.todos.Get()
	active := 0
	for _, item := range all {
		if !item.done {
			active++
		}
	}
	done := len(all) - active
	visible := s.visibleTodos()
	return gust.Article(gust.Props{gust.Class("demo-card demo-card--todo"), gust.ID("todo-demo"), gust.AriaLabelledBy("todo-title")},
		gust.Div(gust.Props{gust.Class("demo-head")},
			gust.Div(gust.Props{gust.Class("demo-heading")},
				gust.P(gust.Props{gust.Class("demo-kicker")}, gust.Text("Map + When + form")),
				gust.H3(gust.Props{gust.ID("todo-title")}, gust.Text("Todos")),
			),
			liveBadge(),
		),
		gust.Form(gust.Props{gust.Class("todo-form"), gust.ID("todo-form"), gust.OnSubmit(s.addTodo)},
			gust.Label(gust.Props{gust.Class("sr-only"), gust.For("todo-input")}, gust.Text("New task")),
			gust.Input(gust.Props{
				gust.Class("todo-input"),
				gust.ID("todo-input"),
				gust.Type("text"),
				gust.Name("todo"),
				gust.Placeholder("What needs doing?"),
				gust.AutoComplete("off"),
				gust.MaxLength(120),
				gust.Value(s.draft.Get()),
				gust.OnInput(func(e gust.Event) { s.draft.Set(e.Value) }),
			}),
			gust.Button(gust.Props{gust.Class("btn btn--primary"), gust.ID("todo-add"), gust.Type("submit")},
				gust.Text("Add"),
			),
		),
		gust.Div(gust.Props{gust.Class("todo-filters"), gust.Role("group"), gust.AriaLabel("Filter todos")},
			s.filterButton("all", "All", len(all)),
			s.filterButton("active", "Active", active),
			s.filterButton("done", "Done", done),
		),
		gust.Div(gust.Props{gust.Class("todo-body")},
			gust.When(len(visible) == 0, s.emptyState(len(all))),
			gust.Ul(gust.Props{gust.Class("todo-list"), gust.ID("todo-list")},
				gust.Map(visible, s.todoRow),
			),
		),
		gust.Div(gust.Props{gust.Class("todo-foot")},
			gust.P(gust.Props{gust.Class("todo-remaining"), gust.ID("todo-remaining"), gust.AriaLive("polite")},
				gust.Text(remainingLabel(active)),
			),
			gust.Button(gust.Props{
				gust.Class("link-button"),
				gust.ID("todo-clear"),
				gust.Type("button"),
				gust.Disabled(done == 0),
				gust.OnClick(s.clearDone),
			}, gust.Text("Clear completed")),
		),
	)
}

func (s *site) filterButton(filter, label string, count int) gust.VNode {
	active := s.filter.Get() == filter
	class := "filter"
	if active {
		class += " is-active"
	}
	return gust.Button(gust.Props{
		gust.Class(class),
		gust.ID("filter-" + filter),
		gust.Type("button"),
		gust.AriaPressed(strconv.FormatBool(active)),
		gust.OnClick(func() { s.filter.Set(filter) }),
	},
		gust.Text(label),
		gust.Span(gust.Props{gust.Class("filter-count")}, gust.Text(strconv.Itoa(count))),
	)
}

func (s *site) emptyState(total int) gust.VNode {
	message := "Your list is empty. Add the first thing above."
	switch s.filter.Get() {
	case "active":
		message = "Nothing active. The wind is calm."
	case "done":
		if total > 0 {
			message = "Nothing completed yet. Plenty of time."
		}
	}
	return gust.Div(gust.Props{gust.Class("empty-state"), gust.ID("todo-empty")},
		windMark("empty-mark"),
		gust.P(nil, gust.Text(message)),
	)
}

func (s *site) todoRow(item todo) gust.VNode {
	class := "todo"
	if item.done {
		class += " is-done"
	}
	checkID := "todo-check-" + strconv.Itoa(item.id)
	return gust.Li(gust.Props{gust.Class(class)},
		gust.Label(gust.Props{gust.Class("todo-main"), gust.For(checkID)},
			gust.Input(gust.Props{
				gust.Class("todo-check"),
				gust.ID(checkID),
				gust.Type("checkbox"),
				gust.Checked(item.done),
				gust.OnChange(func(e gust.Event) { s.setDone(item.id, e.Checked) }),
			}),
			gust.Span(gust.Props{gust.Class("todo-text")}, gust.Text(item.text)),
		),
		gust.Button(gust.Props{
			gust.Class("todo-delete"),
			gust.Type("button"),
			gust.AriaLabel("Delete " + item.text),
			gust.Title("Delete"),
			gust.OnClick(func() { s.remove(item.id) }),
		}, gust.Text("×")),
	)
}

func remainingLabel(active int) string {
	if active == 1 {
		return "1 task left"
	}
	return strconv.Itoa(active) + " tasks left"
}

// addTodo handles the form submit: stop the page navigation, trim the draft,
// append to a fresh slice and clear the controlled input.
func (s *site) addTodo(e gust.Event) {
	e.PreventDefault()
	text := strings.TrimSpace(s.draft.Get())
	if text == "" {
		return
	}
	current := s.todos.Get()
	next := make([]todo, len(current), len(current)+1)
	copy(next, current)
	next = append(next, todo{id: s.nextID, text: text})
	s.nextID++
	s.todos.Set(next)
	s.draft.Set("")
	if s.filter.Get() == "done" {
		s.filter.Set("all")
	}
}

func (s *site) setDone(id int, done bool) {
	current := s.todos.Get()
	next := make([]todo, len(current))
	copy(next, current)
	for i := range next {
		if next[i].id == id {
			next[i].done = done
		}
	}
	s.todos.Set(next)
}

func (s *site) remove(id int) {
	current := s.todos.Get()
	next := make([]todo, 0, len(current))
	for _, item := range current {
		if item.id != id {
			next = append(next, item)
		}
	}
	s.todos.Set(next)
}

func (s *site) clearDone() {
	current := s.todos.Get()
	next := make([]todo, 0, len(current))
	for _, item := range current {
		if !item.done {
			next = append(next, item)
		}
	}
	s.todos.Set(next)
}

func (s *site) visibleTodos() []todo {
	all := s.todos.Get()
	switch s.filter.Get() {
	case "active":
		out := make([]todo, 0, len(all))
		for _, item := range all {
			if !item.done {
				out = append(out, item)
			}
		}
		return out
	case "done":
		out := make([]todo, 0, len(all))
		for _, item := range all {
			if item.done {
				out = append(out, item)
			}
		}
		return out
	default:
		return all
	}
}

func (s *site) devLoop() gust.VNode {
	return gust.Section(gust.Props{gust.Class("dev-loop"), gust.ID("dev-loop"), gust.AriaLabelledBy("dev-title")},
		gust.Div(gust.Props{gust.Class("wrap dev-grid")},
			gust.Div(gust.Props{gust.Class("dev-copy")},
				gust.P(gust.Props{gust.Class("eyebrow")}, gust.Text("The dev loop")),
				gust.H2(gust.Props{gust.ID("dev-title")}, gust.Text("Edit Go. Watch the browser.")),
				gust.P(gust.Props{gust.Class("section-lede")},
					gust.Text("gust dev compiles your package, serves the folder and reloads open tabs. "+
						"Compile errors are pushed into the page while the last good build keeps working."),
				),
				gust.Ol(gust.Props{gust.Class("dev-steps")},
					gust.Li(nil,
						gust.Text("Run "),
						gust.Code(gust.Props{gust.Class("inline-code")}, gust.Text(`gust dev -dir examples/website -title "Gust — reactive Go, all the way to the browser"`)),
						gust.Text(" and open the printed URL."),
					),
					gust.Li(nil,
						gust.Text("Edit a Go file to rebuild, or change CSS, HTML or JS to reload instantly."),
					),
					gust.Li(nil,
						gust.Text("Run "),
						gust.Code(gust.Props{gust.Class("inline-code")}, gust.Text(`gust build -dir examples/website -title "Gust — reactive Go, all the way to the browser"`)),
						gust.Text(" to write a self-contained site to "),
						gust.Code(gust.Props{gust.Class("inline-code")}, gust.Text("dist/")),
						gust.Text("."),
					),
				),
			),
			terminalCard(),
		),
	)
}

func terminalCard() gust.VNode {
	return gust.Figure(gust.Props{gust.Class("terminal")},
		gust.Div(gust.Props{gust.Class("terminal-bar")},
			trafficLights(),
			gust.Span(gust.Props{gust.Class("terminal-title")}, gust.Text("~/gust — gust dev")),
		),
		gust.Pre(gust.Props{gust.Class("terminal-code"), gust.Role("region"), gust.Attr("tabindex", "0"), gust.AriaLabel("Example gust dev terminal session")},
			gust.Code(nil,
				termLine(term("$ ", "term-prompt"), term(`gust dev -dir examples/website -title "Gust — reactive Go, all the way to the browser"`, "")),
				termLine(term("serving ", "term-dim"), term("http://localhost:8080", "term-ok")),
				termLine(term("watching /home/you/gust for Go sources and examples/website for everything else", "term-dim")),
				termLine(term("building examples/website", "term-dim")),
				termLine(term("build finished in 318ms", "term-ok")),
				termLine(),
				termLine(term("# edit examples/website/main.go", "term-comment")),
				termLine(term("building examples/website", "term-dim")),
				termLine(term("build finished in 94ms", "term-ok")),
				termLine(term("reloading pages: examples/website/main.go", "term-dim")),
				termLine(),
				termLine(term("# a typo makes it into the page", "term-comment")),
				termLine(term("building examples/website", "term-dim")),
				termLine(term("build failed in 71ms:", "term-err")),
				termLine(term("./main.go:42:9: undefined: gust.Signal", "term-err")),
			),
		),
		gust.Figcaption(gust.Props{gust.Class("terminal-note")},
			gust.Text("The page keeps the last good build and shows the compiler output in an overlay."),
		),
	)
}

func (s *site) api() gust.VNode {
	return gust.Section(gust.Props{gust.Class("api"), gust.ID("api"), gust.AriaLabelledBy("api-title")},
		gust.Div(gust.Props{gust.Class("wrap")},
			sectionHead("Under the hood", "api-title", "A small API with sharp edges.",
				"Typed element constructors name static tags at compile time. State lives in signals created once, outside the render function; every Set schedules a render of the root."),
			gust.Div(gust.Props{gust.Class("api-grid")},
				gust.Div(gust.Props{gust.Class("api-code")},
					apiCode(),
					gust.Ul(gust.Props{gust.Class("api-signatures"), gust.AriaLabel("Core API")},
						signature("gust.NewSignal(0)"),
						signature(`gust.Div(props, kids...)`),
						signature(`gust.Text("hi")`),
						signature("gust.Fragment(...)"),
						signature("gust.When(ok, node)"),
						signature("gust.Map(items, fn)"),
						signature(`gust.Run("#app", view)`),
					),
				),
				gust.Div(gust.Props{gust.Class("api-notes")},
					apiNote("Signals invalidate the root", "There are no subscriptions or selectors to wire. A Set schedules one render on the next animation frame, however many signals changed."),
					apiNote("Positional diff, v0", "Children line up by index. Inserting at the top of a list updates every row after it; keys are deliberately not in v0."),
					apiNote("Stdlib-only core", "The framework package has no third-party imports. Six delegated listeners on the mount container handle every event."),
					apiNote("One root per page", "Run mounts and then blocks forever. Mount exists for tests and custom boot code, and both require a js/wasm build."),
				),
			),
		),
	)
}

func apiCode() gust.VNode {
	return codeCard("todos.go", "items.Set(next) with a fresh slice is the only update path.",
		codeLine(kw("package"), gust.Text(" main")),
		codeLine(),
		codeLine(kw("import"), gust.Text(" "), tok("tok-str", `"github.com/eliothedeman/gust"`)),
		codeLine(),
		codeLine(kw("type"), gust.Text(" "), typ("Todo"), gust.Text(" "), kw("struct"), gust.Text(" {")),
		codeLine(gust.Text("    Text "), typ("string")),
		codeLine(gust.Text("    Done "), typ("bool")),
		codeLine(gust.Text("}")),
		codeLine(),
		codeLine(kw("var"), gust.Text(" items = "), pkg("gust"), gust.Text("."), fn("NewSignal"), gust.Text("("), tok("tok-punct", "[]"), typ("Todo"), gust.Text("{")),
		codeLine(gust.Text("    {Text: "), tok("tok-str", `"Sketch the site"`), gust.Text(", Done: "), num("true"), gust.Text("},")),
		codeLine(gust.Text("    {Text: "), tok("tok-str", `"Ship it"`), gust.Text(", Done: "), num("false"), gust.Text("},")),
		codeLine(gust.Text("})")),
		codeLine(),
		codeLine(kw("func"), gust.Text(" "), fn("view"), gust.Text("() "), pkg("gust"), gust.Text("."), typ("VNode"), gust.Text(" {")),
		codeLine(gust.Text("    list := items."), fn("Get"), gust.Text("()")),
		codeLine(gust.Text("    "), kw("return"), gust.Text(" "), pkg("gust"), gust.Text("."), fn("Div"), gust.Text("("), kw("nil"), gust.Text(",")),
		codeLine(gust.Text("        "), pkg("gust"), gust.Text("."), fn("When"), gust.Text("("), fn("len"), gust.Text("(list) == "), num("0"), gust.Text(",")),
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("("), tok("tok-str", `"Nothing left."`), gust.Text("),")),
		codeLine(gust.Text("        ),")),
		codeLine(gust.Text("        "), pkg("gust"), gust.Text("."), fn("Ul"), gust.Text("("), kw("nil"), gust.Text(",")),
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("Map"), gust.Text("(list, "), kw("func"), gust.Text("(t "), typ("Todo"), gust.Text(") "), pkg("gust"), gust.Text("."), typ("VNode"), gust.Text(" {")),
		codeLine(gust.Text("                "), kw("return"), gust.Text(" "), pkg("gust"), gust.Text("."), fn("Li"), gust.Text("("), kw("nil"), gust.Text(",")),
		codeLine(gust.Text("                    "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("(t.Text),")),
		codeLine(gust.Text("                )")),
		codeLine(gust.Text("            }),")),
		codeLine(gust.Text("        ),")),
		codeLine(gust.Text("    )")),
		codeLine(gust.Text("}")),
	)
}

func (s *site) footer() gust.VNode {
	return gust.Footer(gust.Props{gust.Class("site-footer")},
		gust.Div(gust.Props{gust.Class("wrap footer-inner")},
			gust.Div(gust.Props{gust.Class("footer-top")},
				gust.Div(gust.Props{gust.Class("footer-brand")},
					gust.A(gust.Props{gust.Class("brand brand--footer"), gust.Href("#top"), gust.AriaLabel("Gust, back to top")},
						windMark("wind-mark"),
						gust.Span(gust.Props{gust.Class("brand-name")}, gust.Text("gust")),
					),
					gust.P(nil, gust.Text("Reactive Go, all the way to the browser.")),
				),
				gust.Nav(gust.Props{gust.Class("footer-nav"), gust.AriaLabel("Footer")},
					navLink("#demos", "Demos"),
					navLink("#dev-loop", "Dev loop"),
					navLink("#api", "Source / API"),
					gust.A(gust.Props{gust.Class("nav-link"), gust.Href("https://github.com/eliothedeman/gust"), gust.Rel("noopener")},
						gust.Text("GitHub"),
					),
				),
			),
			gust.Div(gust.Props{gust.Class("footer-bottom")},
				gust.P(gust.Props{gust.Class("footer-meta")},
					gust.Text("Built with Go and WebAssembly. No trackers, no external requests."),
				),
				gust.A(gust.Props{gust.Class("back-top"), gust.Href("#top")}, gust.Text("Back to top ↑")),
			),
		),
	)
}

func sectionHead(eyebrow, id, title, lede string) gust.VNode {
	return gust.Div(gust.Props{gust.Class("section-head")},
		gust.P(gust.Props{gust.Class("eyebrow")}, gust.Text(eyebrow)),
		gust.H2(gust.Props{gust.ID(id)}, gust.Text(title)),
		gust.P(gust.Props{gust.Class("section-lede")}, gust.Text(lede)),
	)
}

func feature(number, title, body string) gust.VNode {
	return gust.Article(gust.Props{gust.Class("feature")},
		gust.Span(gust.Props{gust.Class("feature-number"), gust.AriaHidden("true")}, gust.Text(number)),
		gust.H3(nil, gust.Text(title)),
		gust.P(nil, gust.Text(body)),
	)
}

func navLink(href, label string) gust.VNode {
	return gust.A(gust.Props{gust.Class("nav-link"), gust.Href(href)}, gust.Text(label))
}

func liveBadge() gust.VNode {
	return gust.Span(gust.Props{gust.Class("live-badge")},
		gust.Span(gust.Props{gust.Class("live-dot"), gust.AriaHidden("true")}),
		gust.Text("live"),
	)
}

func apiNote(title, body string) gust.VNode {
	return gust.Div(gust.Props{gust.Class("api-note")},
		gust.H3(nil, gust.Text(title)),
		gust.P(nil, gust.Text(body)),
	)
}

func signature(text string) gust.VNode {
	return gust.Li(gust.Props{gust.Class("sig")}, gust.Text(text))
}

// windMark draws three short rules, the site's decorative wind mark.
func windMark(class string) gust.VNode {
	return gust.Span(gust.Props{gust.Class(class), gust.AriaHidden("true")},
		gust.Span(gust.Props{gust.Class("wind-line wind-line--1")}),
		gust.Span(gust.Props{gust.Class("wind-line wind-line--2")}),
		gust.Span(gust.Props{gust.Class("wind-line wind-line--3")}),
	)
}

func codeCard(file, note string, lines ...gust.VNode) gust.VNode {
	return gust.Figure(gust.Props{gust.Class("code-card")},
		gust.Div(gust.Props{gust.Class("code-bar")},
			trafficLights(),
			gust.Span(gust.Props{gust.Class("code-file")}, gust.Text(file)),
			gust.Span(gust.Props{gust.Class("code-lang")}, gust.Text("Go")),
		),
		gust.Pre(gust.Props{gust.Class("code"), gust.Role("region"), gust.Attr("tabindex", "0"), gust.AriaLabel("Go source: " + file)},
			gust.Code(nil, lines...),
		),
		gust.Figcaption(gust.Props{gust.Class("code-note")},
			gust.Span(gust.Props{gust.Class("code-note-dot"), gust.AriaHidden("true")}),
			gust.Text(note),
		),
	)
}

func trafficLights() gust.VNode {
	return gust.Span(gust.Props{gust.Class("traffic"), gust.AriaHidden("true")},
		gust.Span(gust.Props{gust.Class("dot dot--red")}),
		gust.Span(gust.Props{gust.Class("dot dot--amber")}),
		gust.Span(gust.Props{gust.Class("dot dot--green")}),
	)
}

func codeLine(nodes ...gust.VNode) gust.VNode {
	return gust.Span(gust.Props{gust.Class("src-line")}, nodes...)
}

func termLine(nodes ...gust.VNode) gust.VNode {
	return gust.Span(gust.Props{gust.Class("term-line")}, nodes...)
}

func term(text, class string) gust.VNode {
	if class == "" {
		return gust.Text(text)
	}
	return gust.Span(gust.Props{gust.Class(class)}, gust.Text(text))
}

func tok(class, text string) gust.VNode {
	return gust.Span(gust.Props{gust.Class(class)}, gust.Text(text))
}

func kw(text string) gust.VNode  { return tok("tok-kw", text) }
func fn(text string) gust.VNode  { return tok("tok-fn", text) }
func typ(text string) gust.VNode { return tok("tok-type", text) }
func pkg(text string) gust.VNode { return tok("tok-pkg", text) }
func num(text string) gust.VNode { return tok("tok-num", text) }
