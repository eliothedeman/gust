//go:build js && wasm

package gust

import (
	"strconv"
	"syscall/js"
)

// gidProp is the property through which an element finds its handlers.
const gidProp = "__gust"

var (
	mounted   bool
	container js.Value     // the mount container
	doc       js.Value     // the document nodes are created with
	renderFn  func() VNode // the mounted render function
	tree      []VNode      // root children of the last render

	handlers = map[int]handlerEntry{} // handler id → props of the element's current node
	gidSeq   int                      // last handler id handed out
	gen      uint64                   // number of renders so far

	scheduled bool    // a frame has been requested and not run yet
	frame     js.Func // the requestAnimationFrame callback
	listener  js.Func // the listener registered for every event name
)

// handlerEntry holds the handlers of one element. Every render rebinds the
// handlers of the elements that still have handlers; entries that were not
// rebound belong to elements that were removed or lost their handlers, and
// are swept.
type handlerEntry struct {
	props Props
	gen   uint64
}

// Mount renders into the element selector matches and keeps it in sync with
// the signals that change afterwards. It returns once the first render is
// done; later renders run on animation frames.
//
// Mount panics if no element matches selector or if a root is already
// mounted: a page has exactly one mounted root. Classes registered with
// RegisterClass are installed before the first render.
func Mount(selector string, render func() VNode) {
	if mounted {
		panic("gust: Mount: a root is already mounted; gust mounts exactly one root per page")
	}
	doc = js.Global().Get("document")
	container = doc.Call("querySelector", selector)
	if container.IsNull() || container.IsUndefined() {
		panic("gust: Mount: no element matches selector " + strconv.Quote(selector))
	}
	installRegisteredClasses(doc)
	mounted = true
	container.Set("textContent", "")
	frame = js.FuncOf(func(js.Value, []js.Value) any {
		scheduled = false
		flush()
		return nil
	})
	listener = js.FuncOf(func(_ js.Value, args []js.Value) any {
		dispatch(args[0])
		return nil
	})
	for _, name := range eventNames {
		container.Call("addEventListener", name, listener.Value)
	}
	renderFn = render
	invalidateRoot = schedule
	flush()
}

// Run mounts and then blocks forever, leaving control to the browser.
func Run(selector string, render func() VNode) {
	Mount(selector, render)
	select {}
}

// flush renders, diffs the result against the mounted tree and applies the
// patches.
func flush() {
	next := rootList(renderFn())
	patches := Diff(tree, next)
	gen++
	applyPatches(patches)
	for id, entry := range handlers {
		if entry.gen != gen {
			delete(handlers, id)
		}
	}
	tree = next
}

// schedule requests one frame for every signal change of the current tick.
func schedule() {
	if scheduled {
		return
	}
	scheduled = true
	js.Global().Call("requestAnimationFrame", frame.Value)
}

// dispatch calls the handler of the target of ev or of its nearest ancestor
// that has one for the event's type.
func dispatch(ev js.Value) {
	name := ev.Get("type").String()
	key := "on" + name
	target := ev.Get("target")
	for t := target; t.Type() == js.TypeObject; t = t.Get("parentNode") {
		gid := t.Get(gidProp)
		if gid.Type() != js.TypeNumber {
			continue
		}
		prop, ok := handlers[gid.Int()].props.get(key)
		if !ok {
			continue
		}
		handler := prop.value
		e := Event{
			Type:           name,
			Value:          textProp(target, "value"),
			Checked:        flagProp(target, "checked"),
			Key:            textProp(ev, "key"),
			PreventDefault: func() { ev.Call("preventDefault") },
		}
		switch handler := handler.(type) {
		case func(Event):
			handler(e)
		case func():
			handler()
		}
		return
	}
}

// bind makes props the handler source of el. A fresh element gets a new
// handler id; an existing one keeps its id, or gets one if it had none.
func bind(el js.Value, props Props, fresh bool) {
	id := 0
	if !fresh {
		if gid := el.Get(gidProp); gid.Type() == js.TypeNumber {
			id = gid.Int()
		}
	}
	if id == 0 {
		gidSeq++
		id = gidSeq
		el.Set(gidProp, id)
	}
	handlers[id] = handlerEntry{props: props, gen: gen}
}

// applyPatches applies patches to the mounted DOM.
func applyPatches(patches []Patch) {
	r := resolver{nodes: []js.Value{container}, lists: []js.Value{{}}}
	for _, p := range patches {
		switch p.Kind {
		case patchText:
			r.at(p.Path).Set("nodeValue", p.Text)
		case patchAttr:
			applyProp(r.at(p.Path), p.Name, p.Value)
		case patchBind:
			if p.Node.hasEvents {
				bind(r.at(p.Path), p.Node.props, false)
			}
		case patchReplace:
			parent := r.at(p.Path)
			parent.Call("replaceChild", build(p.Node), r.child(p.Index))
		case patchRemove:
			parent := r.at(p.Path)
			parent.Call("removeChild", r.child(p.Index))
		case patchAppend:
			r.at(p.Path).Call("appendChild", build(p.Node))
		}
	}
}

// resolver turns paths into DOM nodes. Patches arrive in depth-first order,
// so it keeps the nodes along the last path it resolved, with their child
// lists, and walks only the part of the next path that differs from it. A
// child list can be kept across patches because childNodes is live.
type resolver struct {
	path  []int
	nodes []js.Value // nodes[i] is the node at path[:i]; nodes[0] is the container
	lists []js.Value // lists[i] is the childNodes of nodes[i], once fetched
}

func (r *resolver) at(path []int) js.Value {
	i := 0
	for i < len(path) && i < len(r.path) && path[i] == r.path[i] {
		i++
	}
	r.path = append(r.path[:i], path[i:]...)
	r.nodes = r.nodes[:i+1]
	r.lists = r.lists[:i+1]
	for _, index := range path[i:] {
		r.nodes = append(r.nodes, r.child(index))
		r.lists = append(r.lists, js.Value{})
	}
	return r.nodes[len(r.nodes)-1]
}

// child returns the child at index of the node resolved last.
func (r *resolver) child(index int) js.Value {
	last := len(r.nodes) - 1
	if r.lists[last].IsUndefined() {
		r.lists[last] = r.nodes[last].Get("childNodes")
	}
	return r.lists[last].Index(index)
}

// build creates the DOM for a node that has no counterpart in the mounted
// tree.
func build(v VNode) js.Value {
	if v.kind == kindText {
		return doc.Call("createTextNode", v.str)
	}
	el := doc.Call("createElement", v.str)
	for _, prop := range v.props {
		key, val := prop.name, prop.value
		if key == "value" || isEventProp(key) {
			continue
		}
		applyProp(el, key, domValue(key, true, val))
	}
	if v.hasEvents {
		bind(el, v.props, true)
	}
	for i := range v.kids {
		el.Call("appendChild", build(v.kids[i]))
	}
	// Last, so that the value of a select applies to its options.
	if prop, ok := v.props.get("value"); ok {
		applyProp(el, "value", domValue("value", true, prop.value))
	}
	return el
}

// applyProp applies one property to an element. A nil value removes an
// attribute and leaves the value property as it is; "value", "checked" and
// "disabled" are assigned as DOM properties and every other property is set
// as an attribute.
func applyProp(el js.Value, name string, value any) {
	switch value := value.(type) {
	case nil:
		if name != "value" {
			el.Call("removeAttribute", name)
		}
	case bool:
		el.Set(name, value)
	case string:
		if name != "value" {
			el.Call("setAttribute", name, value)
			break
		}
		// Assigned only when it differs, so that typing into an input
		// rendered without "value" is not undone.
		if current := el.Get("value"); current.Type() != js.TypeString || current.String() != value {
			el.Set("value", value)
		}
	}
}

// textProp returns the string property name of obj, or "" when it is not a
// string.
func textProp(obj js.Value, name string) string {
	value := obj.Get(name)
	if value.Type() == js.TypeString {
		return value.String()
	}
	return ""
}

// flagProp returns the boolean property name of el, or false when it is not
// a boolean.
func flagProp(el js.Value, name string) bool {
	value := el.Get(name)
	return value.Type() == js.TypeBoolean && value.Bool()
}
