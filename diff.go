package gust

import (
	"fmt"
	"slices"
	"strconv"
)

type patchKind uint8

const (
	patchText    patchKind = iota + 1 // set the text of the node at Path
	patchAttr                         // set or remove one property of the node at Path
	patchBind                         // make the handlers of Node the handlers of the node at Path
	patchReplace                      // replace child Index of the node at Path with Node
	patchRemove                       // remove child Index from the node at Path
	patchAppend                       // append Node to the node at Path
)

// Patch is one change to a mounted tree.
type Patch struct {
	Kind  patchKind
	Path  []int  // child indices leading from the mount container; for Replace, Remove and Append they lead to the parent
	Index int    // replaced or removed child, for Replace and Remove
	Name  string // property name, for Attr
	Value any    // Attr: nil, a string or a bool as produced by domValue
	Text  string // Text: the new text
	Node  VNode  // Replace and Append: the node to build; Bind: the node providing the handlers
}

// Diff returns the patches that turn old into new. Both are flattened child
// lists: the children of one parent, with no fragments or empty nodes in
// them. Children are compared by position: a pair with different kinds or
// tags is replaced, otherwise its properties and children are compared.
// Extra old children are removed and extra new children are appended.
//
// Applied in order to a tree equal to old, the patches yield new.
func Diff(old, new []VNode) []Patch {
	var d differ
	d.list(old, new)
	return d.patches
}

type differ struct {
	path    []int // child indices of the node being compared
	patches []Patch
}

// list compares two child lists. d.path is the path of their parent.
func (d *differ) list(old, new []VNode) {
	n := min(len(old), len(new))
	for i := range n {
		o, w := old[i], new[i]
		if o.kind != w.kind || (o.kind == kindEl && o.str != w.str) {
			d.emit(Patch{Kind: patchReplace, Index: i, Node: w})
			continue
		}
		d.path = append(d.path, i)
		if o.kind == kindText {
			if o.str != w.str {
				d.emit(Patch{Kind: patchText, Text: w.str})
			}
		} else {
			d.element(o, w)
		}
		d.path = d.path[:len(d.path)-1]
	}
	for i := len(old) - 1; i >= n; i-- {
		d.emit(Patch{Kind: patchRemove, Index: i})
	}
	for _, node := range new[n:] {
		d.emit(Patch{Kind: patchAppend, Node: node})
	}
}

// element compares two elements with the same tag. d.path is their path.
func (d *differ) element(o, w VNode) {
	var value any // the value property, applied after the children
	var setValue bool
	for _, prop := range w.props {
		key, val := prop.name, prop.value
		if isEventProp(key) {
			continue
		}
		wv := domValue(key, true, val)
		if sameValue(propValue(o.props, key), wv) {
			continue
		}
		if key == "value" {
			value, setValue = wv, true
			continue
		}
		d.emit(Patch{Kind: patchAttr, Name: key, Value: wv})
	}
	for _, prop := range o.props {
		key := prop.name
		if isEventProp(key) {
			continue
		}
		if _, kept := w.props.get(key); kept {
			continue
		}
		wv := domValue(key, false, nil)
		if sameValue(propValue(o.props, key), wv) {
			continue
		}
		if key == "value" {
			value, setValue = wv, true
			continue
		}
		d.emit(Patch{Kind: patchAttr, Name: key, Value: wv})
	}
	// Handlers are rebound on every render: two closures cannot be told
	// apart, so a changed handler cannot be detected any other way.
	if o.hasEvents || w.hasEvents {
		d.emit(Patch{Kind: patchBind, Node: w})
	}
	d.list(o.kids, w.kids)
	// Last, so that the value of a select is applied to its new options.
	if setValue {
		d.emit(Patch{Kind: patchAttr, Name: "value", Value: value})
	}
}

// emit stores p with a copy of the current path.
func (d *differ) emit(p Patch) {
	if len(d.path) > 0 {
		p.Path = slices.Clone(d.path)
	}
	d.patches = append(d.patches, p)
}

func propValue(props Props, key string) any {
	prop, ok := props.get(key)
	return domValue(key, ok, prop.value)
}

// domValue is what the DOM runtime applies for key. had tells whether the
// key is present in Props and val is its value. The result is nil to leave
// the DOM as it is or remove an attribute, a bool for the checked and
// disabled properties, or a string.
func domValue(key string, had bool, val any) any {
	if !had {
		if key == "checked" || key == "disabled" {
			return false
		}
		return nil
	}
	switch key {
	case "checked", "disabled":
		return val.(bool)
	case "value":
		return valueText(val)
	}
	if b, ok := val.(bool); ok {
		if !b {
			return nil
		}
		return ""
	}
	return valueText(val)
}

// valueText formats a string or a number the way the DOM receives it.
func valueText(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	panic("gust: property value of unsupported type " + fmt.Sprintf("%T", v))
}

// sameValue compares two values produced by domValue.
func sameValue(a, b any) bool {
	switch a := a.(type) {
	case nil:
		return b == nil
	case string:
		s, ok := b.(string)
		return ok && a == s
	case bool:
		c, ok := b.(bool)
		return ok && a == c
	}
	return false
}
