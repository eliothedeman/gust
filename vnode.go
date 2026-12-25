package gust

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Props holds the attributes, DOM properties and event handlers of an element.
//
// There are three kinds of entries:
//
//   - Attributes, such as "class", "id", "style", "href", "title",
//     "placeholder", "type", "aria-label" or "data-id", take a string, bool,
//     int, int64 or float64. A string is used as is, numbers are formatted
//     with strconv, true sets the attribute to "" and false removes it.
//     An absent key and false leave the same DOM state.
//   - DOM properties: "value" takes a string or a number and "checked" and
//     "disabled" take a bool. They are assigned to the properties of the
//     element instead of being set as attributes. An absent "checked" or
//     "disabled" counts as false, so dropping the key sets the property to
//     false. "value" is assigned only when it differs from the element's
//     current value, so that typing into an input is not undone. An absent
//     "value" leaves the property alone, and a property that Props never
//     named is never touched.
//   - Event handlers: "onclick", "oninput", "onchange", "onsubmit",
//     "onkeydown" and "onkeyup" take a func(Event) or a func().
//
// El panics if a key or value breaks these rules.
type Props map[string]any

// Event describes a DOM event delivered to a handler in Props.
type Event struct {
	Type           string // "click", "input", "change", "submit", "keydown" or "keyup"
	Value          string // the value property of the event target
	Checked        bool   // the checked property of the event target
	Key            string // the key of the event, for keyboard events
	PreventDefault func() // cancels the browser's default action for the event
}

// eventNames are the event types that Props can handle, named by their
// "on"-prefixed key.
var eventNames = [...]string{"click", "input", "change", "submit", "keydown", "keyup"}

type vnodeKind uint8

const (
	kindNone     vnodeKind = iota // the zero VNode: renders nothing
	kindText                      // a text node
	kindEl                        // an element
	kindFragment                  // a list of nodes with no element of their own
)

// VNode is one node of a rendered tree. Build trees with El, Text, Fragment,
// When and Map; the zero VNode renders nothing. A VNode is an immutable
// value and may be used in more than one place.
type VNode struct {
	kind      vnodeKind
	hasEvents bool
	str       string // element tag, or the text of a text node
	props     Props
	kids      []VNode // never holds fragments or empty nodes
}

// El returns an element with a tag, props and children. Fragments among the
// children are replaced by their own children and empty nodes are dropped.
//
// El panics if tag is empty, if a property key starts with "on" but is not
// one of the supported event names, or if a value has a type Props does not
// accept.
func El(tag string, props Props, children ...VNode) VNode {
	if tag == "" {
		panic("gust: El: tag must not be empty")
	}
	return VNode{
		kind:      kindEl,
		hasEvents: checkProps(props),
		str:       tag,
		props:     props,
		kids:      flatten(children),
	}
}

// Text returns a text node holding s.
func Text(s string) VNode {
	return VNode{kind: kindText, str: s}
}

// Fragment groups nodes without adding an element. Fragments among the
// children are replaced by their own children and empty nodes are dropped.
func Fragment(children ...VNode) VNode {
	return VNode{kind: kindFragment, kids: flatten(children)}
}

// When returns n if cond is true and an empty node otherwise.
func When(cond bool, n VNode) VNode {
	if cond {
		return n
	}
	return VNode{}
}

// Map returns a fragment holding fn(item) for every item, in order.
func Map[T any](items []T, fn func(T) VNode) VNode {
	nodes := make([]VNode, 0, len(items))
	for _, item := range items {
		nodes = append(nodes, fn(item))
	}
	return Fragment(nodes...)
}

// checkProps validates props and reports whether it holds an event handler.
func checkProps(props Props) (hasEvents bool) {
	for key, value := range props {
		switch {
		case strings.HasPrefix(key, "on"):
			hasEvents = true
			if !isEventName(key) {
				panic("gust: El: unsupported event property " + strconv.Quote(key) +
					"; supported: on" + strings.Join(eventNames[:], ", on"))
			}
			switch value.(type) {
			case func(Event), func():
			default:
				panic(badProp(key, "func(Event) or func()", value))
			}
		case key == "":
			panic("gust: El: property name must not be empty")
		case key == "value":
			switch value.(type) {
			case string, int, int64, float64:
			default:
				panic(badProp(key, "a string or a number", value))
			}
		case key == "checked", key == "disabled":
			if _, ok := value.(bool); !ok {
				panic(badProp(key, "bool", value))
			}
		default:
			switch value.(type) {
			case string, bool, int, int64, float64:
			default:
				panic(badProp(key, "string, bool, int, int64 or float64", value))
			}
		}
	}
	return hasEvents
}

func isEventName(key string) bool {
	return len(key) > 2 && key[:2] == "on" && slices.Contains(eventNames[:], key[2:])
}

// isEventProp reports whether key holds an event handler. El accepts only
// the supported event names, so every "on"-prefixed key is one.
func isEventProp(key string) bool {
	return strings.HasPrefix(key, "on")
}

func badProp(key, needs string, value any) string {
	return "gust: El: property " + strconv.Quote(key) + " needs " + needs + ", got " + fmt.Sprintf("%T", value)
}

// flatten returns nodes with fragments replaced by their children and empty
// nodes dropped. It returns nodes itself when there is nothing to flatten.
func flatten(nodes []VNode) []VNode {
	i := 0
	for i < len(nodes) && nodes[i].kind != kindFragment && nodes[i].kind != kindNone {
		i++
	}
	if i == len(nodes) {
		return nodes
	}
	flat := make([]VNode, 0, len(nodes))
	flat = append(flat, nodes[:i]...)
	for _, n := range nodes[i:] {
		switch n.kind {
		case kindNone:
		case kindFragment:
			flat = append(flat, n.kids...) // already flat
		default:
			flat = append(flat, n)
		}
	}
	return flat
}

// rootList flattens the result of a render function into the children of
// the mount container.
func rootList(root VNode) []VNode {
	switch root.kind {
	case kindFragment:
		return root.kids
	case kindNone:
		return nil
	default:
		return []VNode{root}
	}
}
