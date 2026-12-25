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
		gust.El("a", gust.Props{"class": "skip-link", "href": "#main"},
			gust.Text("Skip to content"),
		),
		s.header(),
		gust.El("main", gust.Props{"id": "main"},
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
	return gust.El("header", gust.Props{"class": "site-header", "id": "top"},
		gust.El("div", gust.Props{"class": "wrap header-inner"},
			gust.El("a", gust.Props{"class": "brand", "href": "#top", "aria-label": "Gust, back to top"},
				windMark("wind-mark"),
				gust.El("span", gust.Props{"class": "brand-name"}, gust.Text("gust")),
				gust.El("span", gust.Props{"class": "brand-tag"}, gust.Text("go → wasm")),
			),
			gust.El("nav", gust.Props{"class": "site-nav", "aria-label": "Primary"},
				navLink("#demos", "Demos"),
				navLink("#dev-loop", "Dev loop"),
				navLink("#api", "Source / API"),
				gust.El("a", gust.Props{"class": "nav-cta", "href": "#demos"},
					gust.Text("Run the demos"),
				),
			),
		),
	)
}

func (s *site) hero() gust.VNode {
	return gust.El("section", gust.Props{"class": "hero", "aria-labelledby": "hero-title"},
		gust.El("div", gust.Props{"class": "wrap hero-grid"},
			gust.El("div", gust.Props{"class": "hero-copy"},
				gust.El("p", gust.Props{"class": "eyebrow"},
					gust.Text("Go → WebAssembly, minus the ceremony"),
				),
				gust.El("h1", gust.Props{"id": "hero-title"},
					gust.Text("Go all the way to the "),
					gust.El("em", nil, gust.Text("browser")),
					gust.Text("."),
				),
				gust.El("p", gust.Props{"class": "lede"},
					gust.Text("Gust is a tiny reactive UI framework written in plain Go. "+
						"Describe the page as a function, hold state in typed signals, and ship "+
						"one WebAssembly module. No npm, no bundler, no JavaScript build chain."),
				),
				gust.El("div", gust.Props{"class": "hero-actions"},
					gust.El("a", gust.Props{"class": "btn btn--primary", "href": "#demos"},
						gust.Text("Try the live demos"),
					),
					gust.El("a", gust.Props{"class": "btn btn--ghost", "href": "#dev-loop"},
						gust.Text("See the dev loop"),
					),
				),
				gust.El("ul", gust.Props{"class": "hero-facts"},
					gust.El("li", nil, gust.Text("stdlib-only core")),
					gust.El("li", nil, gust.Text("no npm, no bundler")),
					gust.El("li", nil, gust.Text("one WebAssembly module")),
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
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("El"), gust.Text("("), tok("tok-str", `"button"`), gust.Text(", "), pkg("gust"), gust.Text("."), typ("Props"), gust.Text("{")),
		codeLine(gust.Text("                "), tok("tok-str", `"onclick"`), gust.Text(": "), kw("func"), gust.Text("() {")),
		codeLine(gust.Text("                    "), gust.Text("count."), fn("Update"), gust.Text("("), kw("func"), gust.Text("(n "), typ("int"), gust.Text(") "), typ("int"), gust.Text(" { "), kw("return"), gust.Text(" n + "), num("1"), gust.Text(" })")),
		codeLine(gust.Text("                "), gust.Text("},")),
		codeLine(gust.Text("            "), gust.Text("}, "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("("), tok("tok-str", `"+1"`), gust.Text(")),")),
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("(strconv."), fn("Itoa"), gust.Text("(count."), fn("Get"), gust.Text("())),")),
		codeLine(gust.Text("        )")),
		codeLine(gust.Text("    })")),
		codeLine(gust.Text("}")),
	)
}

func (s *site) features() gust.VNode {
	return gust.El("section", gust.Props{"class": "features", "aria-labelledby": "features-title"},
		gust.El("div", gust.Props{"class": "wrap"},
			sectionHead("Why it feels light", "features-title", "A framework you can hold in your head.",
				"Small enough to read in an afternoon, typed enough to lean on, and quiet enough to stay out of the way."),
			gust.El("div", gust.Props{"class": "feature-grid"},
				feature("01", "Plain Go components", "A component is a function returning a VNode. No template language, no lifecycle maze: just Go values you can compose, wrap and test."),
				feature("02", "Generic signals", "NewSignal[T] holds state. Get reads it, Set schedules exactly one animation frame, and the mounted root renders again from the top."),
				feature("03", "Built for wasm", "Run mounts a single root. The runtime diffs the fresh tree against the old one and patches only the nodes that changed."),
				feature("04", "Tiny by design", "The framework package imports the standard library only. gust generates the page shell, and wasm_exec.js boots your module."),
			),
		),
	)
}

func (s *site) demos() gust.VNode {
	return gust.El("section", gust.Props{"class": "demos", "id": "demos", "aria-labelledby": "demos-title"},
		gust.El("div", gust.Props{"class": "wrap"},
			sectionHead("Live demos", "demos-title", "Every pixel below is Go.",
				"Click, type, filter. These controls are wired to generics and plain slices; the JavaScript on this page only loads the module."),
			gust.El("div", gust.Props{"class": "demo-grid"},
				s.counterDemo(),
				s.todoDemo(),
			),
			gust.El("p", gust.Props{"class": "demo-foot"},
				gust.Text("Both demos share one render pass: signals invalidate the root, the tree is diffed by position, and the DOM follows."),
			),
		),
	)
}

func (s *site) counterDemo() gust.VNode {
	n := s.count.Get()
	step := s.step.Get()
	return gust.El("article", gust.Props{"class": "demo-card", "id": "counter-demo", "aria-labelledby": "counter-title"},
		gust.El("div", gust.Props{"class": "demo-head"},
			gust.El("div", gust.Props{"class": "demo-heading"},
				gust.El("p", gust.Props{"class": "demo-kicker"}, gust.Text("Signal + event")),
				gust.El("h3", gust.Props{"id": "counter-title"}, gust.Text("Counter")),
			),
			liveBadge(),
		),
		gust.El("div", gust.Props{"class": "counter-readout"},
			gust.El("span", gust.Props{"class": "counter-value", "id": "counter-value"}, gust.Text(strconv.Itoa(n))),
			gust.El("span", gust.Props{"class": "counter-unit"}, gust.Text("on the dial")),
		),
		gust.El("p", gust.Props{"class": "counter-status", "id": "counter-status", "aria-live": "polite"}, gust.Text(counterStatus(n))),
		gust.El("div", gust.Props{"class": "counter-controls"},
			gust.El("button", gust.Props{
				"class":      "btn btn--square btn--soft",
				"id":         "counter-decrement",
				"type":       "button",
				"aria-label": "Decrease by " + strconv.Itoa(step),
				"onclick":    func() { s.count.Update(func(v int) int { return v - s.step.Get() }) },
			}, gust.Text("−")),
			gust.El("button", gust.Props{
				"class":    "btn btn--reset",
				"id":       "counter-reset",
				"type":     "button",
				"disabled": n == 0,
				"onclick":  func() { s.count.Set(0) },
			}, gust.Text("Reset")),
			gust.El("button", gust.Props{
				"class":      "btn btn--primary btn--square",
				"id":         "counter-increment",
				"type":       "button",
				"aria-label": "Increase by " + strconv.Itoa(step),
				"onclick":    func() { s.count.Update(func(v int) int { return v + s.step.Get() }) },
			}, gust.Text("+")),
		),
		gust.El("div", gust.Props{"class": "step-row"},
			gust.El("span", gust.Props{"class": "step-label", "id": "step-label"}, gust.Text("Step")),
			gust.El("div", gust.Props{"class": "step-group", "role": "group", "aria-labelledby": "step-label"},
				stepButton(s, 1),
				stepButton(s, 5),
				stepButton(s, 10),
			),
			gust.El("span", gust.Props{"class": "step-hint"}, gust.Text("per click")),
		),
	)
}

func stepButton(s *site, value int) gust.VNode {
	active := s.step.Get() == value
	class := "step"
	if active {
		class += " is-active"
	}
	return gust.El("button", gust.Props{
		"class":        class,
		"type":         "button",
		"id":           "counter-step-" + strconv.Itoa(value),
		"aria-pressed": strconv.FormatBool(active),
		"onclick":      func() { s.step.Set(value) },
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
	return gust.El("article", gust.Props{"class": "demo-card demo-card--todo", "id": "todo-demo", "aria-labelledby": "todo-title"},
		gust.El("div", gust.Props{"class": "demo-head"},
			gust.El("div", gust.Props{"class": "demo-heading"},
				gust.El("p", gust.Props{"class": "demo-kicker"}, gust.Text("Map + When + form")),
				gust.El("h3", gust.Props{"id": "todo-title"}, gust.Text("Todos")),
			),
			liveBadge(),
		),
		gust.El("form", gust.Props{"class": "todo-form", "id": "todo-form", "onsubmit": s.addTodo},
			gust.El("label", gust.Props{"class": "sr-only", "for": "todo-input"}, gust.Text("New task")),
			gust.El("input", gust.Props{
				"class":        "todo-input",
				"id":           "todo-input",
				"type":         "text",
				"name":         "todo",
				"placeholder":  "What needs doing?",
				"autocomplete": "off",
				"maxlength":    120,
				"value":        s.draft.Get(),
				"oninput":      func(e gust.Event) { s.draft.Set(e.Value) },
			}),
			gust.El("button", gust.Props{"class": "btn btn--primary", "id": "todo-add", "type": "submit"},
				gust.Text("Add"),
			),
		),
		gust.El("div", gust.Props{"class": "todo-filters", "role": "group", "aria-label": "Filter todos"},
			s.filterButton("all", "All", len(all)),
			s.filterButton("active", "Active", active),
			s.filterButton("done", "Done", done),
		),
		gust.El("div", gust.Props{"class": "todo-body"},
			gust.When(len(visible) == 0, s.emptyState(len(all))),
			gust.El("ul", gust.Props{"class": "todo-list", "id": "todo-list"},
				gust.Map(visible, s.todoRow),
			),
		),
		gust.El("div", gust.Props{"class": "todo-foot"},
			gust.El("p", gust.Props{"class": "todo-remaining", "id": "todo-remaining", "aria-live": "polite"},
				gust.Text(remainingLabel(active)),
			),
			gust.El("button", gust.Props{
				"class":    "link-button",
				"id":       "todo-clear",
				"type":     "button",
				"disabled": done == 0,
				"onclick":  s.clearDone,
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
	return gust.El("button", gust.Props{
		"class":        class,
		"id":           "filter-" + filter,
		"type":         "button",
		"aria-pressed": strconv.FormatBool(active),
		"onclick":      func() { s.filter.Set(filter) },
	},
		gust.Text(label),
		gust.El("span", gust.Props{"class": "filter-count"}, gust.Text(strconv.Itoa(count))),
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
	return gust.El("div", gust.Props{"class": "empty-state", "id": "todo-empty"},
		windMark("empty-mark"),
		gust.El("p", nil, gust.Text(message)),
	)
}

func (s *site) todoRow(item todo) gust.VNode {
	class := "todo"
	if item.done {
		class += " is-done"
	}
	checkID := "todo-check-" + strconv.Itoa(item.id)
	return gust.El("li", gust.Props{"class": class},
		gust.El("label", gust.Props{"class": "todo-main", "for": checkID},
			gust.El("input", gust.Props{
				"class":    "todo-check",
				"id":       checkID,
				"type":     "checkbox",
				"checked":  item.done,
				"onchange": func(e gust.Event) { s.setDone(item.id, e.Checked) },
			}),
			gust.El("span", gust.Props{"class": "todo-text"}, gust.Text(item.text)),
		),
		gust.El("button", gust.Props{
			"class":      "todo-delete",
			"type":       "button",
			"aria-label": "Delete " + item.text,
			"title":      "Delete",
			"onclick":    func() { s.remove(item.id) },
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
	return gust.El("section", gust.Props{"class": "dev-loop", "id": "dev-loop", "aria-labelledby": "dev-title"},
		gust.El("div", gust.Props{"class": "wrap dev-grid"},
			gust.El("div", gust.Props{"class": "dev-copy"},
				gust.El("p", gust.Props{"class": "eyebrow"}, gust.Text("The dev loop")),
				gust.El("h2", gust.Props{"id": "dev-title"}, gust.Text("Edit Go. Watch the browser.")),
				gust.El("p", gust.Props{"class": "section-lede"},
					gust.Text("gust dev compiles your package, serves the folder and reloads open tabs. "+
						"Compile errors are pushed into the page while the last good build keeps working."),
				),
				gust.El("ol", gust.Props{"class": "dev-steps"},
					gust.El("li", nil,
						gust.Text("Run "),
						gust.El("code", gust.Props{"class": "inline-code"}, gust.Text(`gust dev -dir examples/website -title "Gust — reactive Go, all the way to the browser"`)),
						gust.Text(" and open the printed URL."),
					),
					gust.El("li", nil,
						gust.Text("Edit a Go file to rebuild, or change CSS, HTML or JS to reload instantly."),
					),
					gust.El("li", nil,
						gust.Text("Run "),
						gust.El("code", gust.Props{"class": "inline-code"}, gust.Text(`gust build -dir examples/website -title "Gust — reactive Go, all the way to the browser"`)),
						gust.Text(" to write a self-contained site to "),
						gust.El("code", gust.Props{"class": "inline-code"}, gust.Text("dist/")),
						gust.Text("."),
					),
				),
			),
			terminalCard(),
		),
	)
}

func terminalCard() gust.VNode {
	return gust.El("figure", gust.Props{"class": "terminal"},
		gust.El("div", gust.Props{"class": "terminal-bar"},
			trafficLights(),
			gust.El("span", gust.Props{"class": "terminal-title"}, gust.Text("~/gust — gust dev")),
		),
		gust.El("pre", gust.Props{"class": "terminal-code", "role": "region", "tabindex": "0", "aria-label": "Example gust dev terminal session"},
			gust.El("code", nil,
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
		gust.El("figcaption", gust.Props{"class": "terminal-note"},
			gust.Text("The page keeps the last good build and shows the compiler output in an overlay."),
		),
	)
}

func (s *site) api() gust.VNode {
	return gust.El("section", gust.Props{"class": "api", "id": "api", "aria-labelledby": "api-title"},
		gust.El("div", gust.Props{"class": "wrap"},
			sectionHead("Under the hood", "api-title", "A small API with sharp edges.",
				"Six constructors cover the whole vocabulary. State lives in signals created once, outside the render function; every Set schedules a render of the root."),
			gust.El("div", gust.Props{"class": "api-grid"},
				gust.El("div", gust.Props{"class": "api-code"},
					apiCode(),
					gust.El("ul", gust.Props{"class": "api-signatures", "aria-label": "Core API"},
						signature("gust.NewSignal(0)"),
						signature(`gust.El("div", props, kids...)`),
						signature(`gust.Text("hi")`),
						signature("gust.Fragment(...)"),
						signature("gust.When(ok, node)"),
						signature("gust.Map(items, fn)"),
						signature(`gust.Run("#app", view)`),
					),
				),
				gust.El("div", gust.Props{"class": "api-notes"},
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
		codeLine(gust.Text("    "), kw("return"), gust.Text(" "), pkg("gust"), gust.Text("."), fn("El"), gust.Text("("), tok("tok-str", `"div"`), gust.Text(", "), kw("nil"), gust.Text(",")),
		codeLine(gust.Text("        "), pkg("gust"), gust.Text("."), fn("When"), gust.Text("("), fn("len"), gust.Text("(list) == "), num("0"), gust.Text(",")),
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("("), tok("tok-str", `"Nothing left."`), gust.Text("),")),
		codeLine(gust.Text("        ),")),
		codeLine(gust.Text("        "), pkg("gust"), gust.Text("."), fn("El"), gust.Text("("), tok("tok-str", `"ul"`), gust.Text(", "), kw("nil"), gust.Text(",")),
		codeLine(gust.Text("            "), pkg("gust"), gust.Text("."), fn("Map"), gust.Text("(list, "), kw("func"), gust.Text("(t "), typ("Todo"), gust.Text(") "), pkg("gust"), gust.Text("."), typ("VNode"), gust.Text(" {")),
		codeLine(gust.Text("                "), kw("return"), gust.Text(" "), pkg("gust"), gust.Text("."), fn("El"), gust.Text("("), tok("tok-str", `"li"`), gust.Text(", "), kw("nil"), gust.Text(",")),
		codeLine(gust.Text("                    "), pkg("gust"), gust.Text("."), fn("Text"), gust.Text("(t.Text),")),
		codeLine(gust.Text("                )")),
		codeLine(gust.Text("            }),")),
		codeLine(gust.Text("        ),")),
		codeLine(gust.Text("    )")),
		codeLine(gust.Text("}")),
	)
}

func (s *site) footer() gust.VNode {
	return gust.El("footer", gust.Props{"class": "site-footer"},
		gust.El("div", gust.Props{"class": "wrap footer-inner"},
			gust.El("div", gust.Props{"class": "footer-top"},
				gust.El("div", gust.Props{"class": "footer-brand"},
					gust.El("a", gust.Props{"class": "brand brand--footer", "href": "#top", "aria-label": "Gust, back to top"},
						windMark("wind-mark"),
						gust.El("span", gust.Props{"class": "brand-name"}, gust.Text("gust")),
					),
					gust.El("p", nil, gust.Text("Reactive Go, all the way to the browser.")),
				),
				gust.El("nav", gust.Props{"class": "footer-nav", "aria-label": "Footer"},
					navLink("#demos", "Demos"),
					navLink("#dev-loop", "Dev loop"),
					navLink("#api", "Source / API"),
					gust.El("a", gust.Props{"class": "nav-link", "href": "https://github.com/eliothedeman/gust", "rel": "noopener"},
						gust.Text("GitHub"),
					),
				),
			),
			gust.El("div", gust.Props{"class": "footer-bottom"},
				gust.El("p", gust.Props{"class": "footer-meta"},
					gust.Text("Built with Go and WebAssembly. No trackers, no external requests."),
				),
				gust.El("a", gust.Props{"class": "back-top", "href": "#top"}, gust.Text("Back to top ↑")),
			),
		),
	)
}

func sectionHead(eyebrow, id, title, lede string) gust.VNode {
	return gust.El("div", gust.Props{"class": "section-head"},
		gust.El("p", gust.Props{"class": "eyebrow"}, gust.Text(eyebrow)),
		gust.El("h2", gust.Props{"id": id}, gust.Text(title)),
		gust.El("p", gust.Props{"class": "section-lede"}, gust.Text(lede)),
	)
}

func feature(number, title, body string) gust.VNode {
	return gust.El("article", gust.Props{"class": "feature"},
		gust.El("span", gust.Props{"class": "feature-number", "aria-hidden": "true"}, gust.Text(number)),
		gust.El("h3", nil, gust.Text(title)),
		gust.El("p", nil, gust.Text(body)),
	)
}

func navLink(href, label string) gust.VNode {
	return gust.El("a", gust.Props{"class": "nav-link", "href": href}, gust.Text(label))
}

func liveBadge() gust.VNode {
	return gust.El("span", gust.Props{"class": "live-badge"},
		gust.El("span", gust.Props{"class": "live-dot", "aria-hidden": "true"}),
		gust.Text("live"),
	)
}

func apiNote(title, body string) gust.VNode {
	return gust.El("div", gust.Props{"class": "api-note"},
		gust.El("h3", nil, gust.Text(title)),
		gust.El("p", nil, gust.Text(body)),
	)
}

func signature(text string) gust.VNode {
	return gust.El("li", gust.Props{"class": "sig"}, gust.Text(text))
}

// windMark draws three short rules, the site's decorative wind mark.
func windMark(class string) gust.VNode {
	return gust.El("span", gust.Props{"class": class, "aria-hidden": "true"},
		gust.El("span", gust.Props{"class": "wind-line wind-line--1"}),
		gust.El("span", gust.Props{"class": "wind-line wind-line--2"}),
		gust.El("span", gust.Props{"class": "wind-line wind-line--3"}),
	)
}

func codeCard(file, note string, lines ...gust.VNode) gust.VNode {
	return gust.El("figure", gust.Props{"class": "code-card"},
		gust.El("div", gust.Props{"class": "code-bar"},
			trafficLights(),
			gust.El("span", gust.Props{"class": "code-file"}, gust.Text(file)),
			gust.El("span", gust.Props{"class": "code-lang"}, gust.Text("Go")),
		),
		gust.El("pre", gust.Props{"class": "code", "role": "region", "tabindex": "0", "aria-label": "Go source: " + file},
			gust.El("code", nil, lines...),
		),
		gust.El("figcaption", gust.Props{"class": "code-note"},
			gust.El("span", gust.Props{"class": "code-note-dot", "aria-hidden": "true"}),
			gust.Text(note),
		),
	)
}

func trafficLights() gust.VNode {
	return gust.El("span", gust.Props{"class": "traffic", "aria-hidden": "true"},
		gust.El("span", gust.Props{"class": "dot dot--red"}),
		gust.El("span", gust.Props{"class": "dot dot--amber"}),
		gust.El("span", gust.Props{"class": "dot dot--green"}),
	)
}

func codeLine(nodes ...gust.VNode) gust.VNode {
	return gust.El("span", gust.Props{"class": "src-line"}, nodes...)
}

func termLine(nodes ...gust.VNode) gust.VNode {
	return gust.El("span", gust.Props{"class": "term-line"}, nodes...)
}

func term(text, class string) gust.VNode {
	if class == "" {
		return gust.Text(text)
	}
	return gust.El("span", gust.Props{"class": class}, gust.Text(text))
}

func tok(class, text string) gust.VNode {
	return gust.El("span", gust.Props{"class": class}, gust.Text(text))
}

func kw(text string) gust.VNode  { return tok("tok-kw", text) }
func fn(text string) gust.VNode  { return tok("tok-fn", text) }
func typ(text string) gust.VNode { return tok("tok-type", text) }
func pkg(text string) gust.VNode { return tok("tok-pkg", text) }
func num(text string) gust.VNode { return tok("tok-num", text) }
