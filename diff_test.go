package gust

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func el(tag string, children ...VNode) VNode {
	return El(tag, nil, children...)
}

func TestDiffTextChange(t *testing.T) {
	old := []VNode{Text("a"), el("div", Text("b"), Text("c"))}
	new := []VNode{Text("a"), el("div", Text("b"), Text("C"))}
	want := []Patch{{Kind: patchText, Path: []int{1, 1}, Text: "C"}}
	if got := Diff(old, new); !reflect.DeepEqual(got, want) {
		t.Fatalf("Diff() = %+v, want %+v", got, want)
	}
}

func TestDiffReplacesMismatchedChildren(t *testing.T) {
	old := []VNode{el("div"), Text("t"), el("b", Text("x"))}
	new := []VNode{Text("s"), el("div"), el("i", Text("x"))}
	want := []Patch{
		{Kind: patchReplace, Index: 0, Node: Text("s")},
		{Kind: patchReplace, Index: 1, Node: el("div")},
		{Kind: patchReplace, Index: 2, Node: el("i", Text("x"))},
	}
	if got := Diff(old, new); !reflect.DeepEqual(got, want) {
		t.Fatalf("Diff() = %+v, want %+v", got, want)
	}
}

func TestDiffTrailingChildren(t *testing.T) {
	items := func(n int) []VNode {
		nodes := make([]VNode, n)
		for i := range nodes {
			nodes[i] = el("li")
		}
		return nodes
	}
	cases := []struct {
		name     string
		old, new []VNode
		want     []Patch
	}{
		{"removed", items(4), items(2), []Patch{{Kind: patchRemove, Index: 3}, {Kind: patchRemove, Index: 2}}},
		{"appended", items(2), items(4), []Patch{{Kind: patchAppend, Node: el("li")}, {Kind: patchAppend, Node: el("li")}}},
		{"mixed", items(4), []VNode{el("li"), el("span"), el("li")}, []Patch{{Kind: patchReplace, Index: 1, Node: el("span")}, {Kind: patchRemove, Index: 3}}},
		{"nothing to do", items(2), items(2), nil},
	}
	for _, c := range cases {
		if got := Diff(c.old, c.new); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: Diff() = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestDiffNestedPaths(t *testing.T) {
	old := []VNode{el("main", el("ul", el("li", Text("a")), el("li", Text("b"))), el("p", Text("c")))}
	new := []VNode{el("main", el("ul", el("li", Text("a")), el("li", Text("B")), el("li", Text("c"))), el("p", Text("d")))}
	want := []Patch{
		{Kind: patchText, Path: []int{0, 0, 1, 0}, Text: "B"},
		{Kind: patchAppend, Path: []int{0, 0}, Node: el("li", Text("c"))},
		{Kind: patchText, Path: []int{0, 1, 0}, Text: "d"},
	}
	if got := Diff(old, new); !reflect.DeepEqual(got, want) {
		t.Fatalf("Diff() = %+v, want %+v", got, want)
	}
}

func TestDiffProps(t *testing.T) {
	old := []VNode{El("input", Props{Class("a"), Title("t"), Placeholder("p"), TabIndex(1), Hidden(true)})}
	new := []VNode{El("input", Props{Class("b"), Title("t"), TabIndex(int64(1)), AriaLabel("x"), Step(0.5)})}
	want := map[string]any{"class": "b", "placeholder": nil, "hidden": nil, "aria-label": "x", "step": "0.5"}
	if got := attrPatches(t, Diff(old, new)); !reflect.DeepEqual(got, want) {
		t.Fatalf("attribute patches = %v, want %v", got, want)
	}
}

func TestDiffDomProperties(t *testing.T) {
	cases := []struct {
		name     string
		old, new VNode
		want     map[string]any
	}{
		{
			"changed and unmanaged",
			El("input", Props{Disabled(true), Checked(false), Value("a"), Property{name: "title", value: false}}),
			El("input", Props{Disabled(false), Checked(true), Title("t")}),
			map[string]any{"disabled": false, "checked": true, "title": "t", "value": nil},
		},
		{
			"absent equals false",
			El("input", Props{Disabled(false), Checked(false), Property{name: "title", value: false}}),
			El("input", nil),
			nil,
		},
		{
			"number formatted like a string",
			El("input", Props{Value(1.5), TabIndex(2)}),
			El("input", Props{Value("1.5"), TabIndex(int64(2)), Class("c")}),
			map[string]any{"class": "c"},
		},
	}
	for _, c := range cases {
		got := attrPatches(t, Diff([]VNode{c.old}, []VNode{c.new}))
		if len(got) == 0 {
			got = nil
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: property patches = %v, want %v", c.name, got, c.want)
		}
	}
}

// attrPatches collects the attribute patches on the root element as a name
// to value map, and fails the test for any other patch.
func attrPatches(t *testing.T, patches []Patch) map[string]any {
	t.Helper()
	attrs := map[string]any{}
	for _, p := range patches {
		if p.Kind != patchAttr || !slices.Equal(p.Path, []int{0}) {
			t.Fatalf("unexpected patch %+v", p)
		}
		attrs[p.Name] = p.Value
	}
	return attrs
}

func TestDiffAppliesValueAfterChildren(t *testing.T) {
	old := []VNode{El("select", Props{Value("a")}, el("option"), el("option"))}
	new := []VNode{El("select", Props{Value("b")}, el("option"), el("option"), el("option"))}
	want := []Patch{
		{Kind: patchAppend, Path: []int{0}, Node: el("option")},
		{Kind: patchAttr, Path: []int{0}, Name: "value", Value: "b"},
	}
	if got := Diff(old, new); !reflect.DeepEqual(got, want) {
		t.Fatalf("Diff() = %+v, want %+v", got, want)
	}
}

func TestDiffHandlers(t *testing.T) {
	cases := []struct {
		name     string
		old, new VNode
	}{
		{
			"changed",
			El("button", Props{OnClick(handler("old")), Title("t")}),
			El("button", Props{OnClick(handler("new")), OnKeyDown(handler0("keys")), Title("t")}),
		},
		{
			"added",
			el("button"),
			El("button", Props{OnClick(handler("new"))}),
		},
		{
			"removed",
			El("button", Props{OnClick(handler("old"))}),
			el("button"),
		},
	}
	for _, c := range cases {
		want := []Patch{{Kind: patchBind, Path: []int{0}, Node: c.new}}
		if got := Diff([]VNode{c.old}, []VNode{c.new}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: Diff() = %+v, want %+v", c.name, got, want)
		}
	}
}

// domNode is a test stand-in for a mounted DOM node: the result of
// materializing a VNode and applying patches to it.
type domNode struct {
	kind     vnodeKind
	str      string
	attrs    map[string]any
	handlers map[string]any
	kids     []*domNode
}

func materialize(v VNode) *domNode {
	n := &domNode{kind: v.kind, str: v.str}
	if v.kind == kindText {
		return n
	}
	n.attrs = map[string]any{}
	for _, prop := range v.props {
		key, val := prop.name, prop.value
		if isEventProp(key) {
			n.addHandler(key, val)
		} else if val = domValue(key, true, val); !isEmpty(val) {
			n.attrs[key] = val
		}
	}
	for _, kid := range v.kids {
		n.kids = append(n.kids, materialize(kid))
	}
	return n
}

func (n *domNode) addHandler(key string, val any) {
	if n.handlers == nil {
		n.handlers = map[string]any{}
	}
	n.handlers[key] = val
}

func materializeAll(nodes []VNode) []*domNode {
	out := make([]*domNode, len(nodes))
	for i, v := range nodes {
		out[i] = materialize(v)
	}
	return out
}

// applyToModel applies patches to the stand-in of a mounted tree and returns
// the resulting root children.
func applyToModel(root []*domNode, patches []Patch) []*domNode {
	page := &domNode{kind: kindFragment, kids: root}
	for _, p := range patches {
		switch p.Kind {
		case patchText:
			page.at(p.Path).str = p.Text
		case patchAttr:
			n := page.at(p.Path)
			if isEmpty(p.Value) {
				delete(n.attrs, p.Name)
			} else {
				n.attrs[p.Name] = p.Value
			}
		case patchBind:
			n := page.at(p.Path)
			n.handlers = nil
			for _, prop := range p.Node.props {
				key, val := prop.name, prop.value
				if isEventProp(key) {
					n.addHandler(key, val)
				}
			}
		case patchReplace:
			parent := page.at(p.Path)
			parent.kids[p.Index] = materialize(p.Node)
		case patchRemove:
			parent := page.at(p.Path)
			parent.kids = slices.Delete(parent.kids, p.Index, p.Index+1)
		case patchAppend:
			parent := page.at(p.Path)
			parent.kids = append(parent.kids, materialize(p.Node))
		}
	}
	return page.kids
}

func (n *domNode) at(path []int) *domNode {
	for _, i := range path {
		n = n.kids[i]
	}
	return n
}

func equalTrees(a, b []*domNode) bool {
	return slices.EqualFunc(a, b, equalNodes)
}

func equalNodes(a, b *domNode) bool {
	if a.kind != b.kind || a.str != b.str || len(a.kids) != len(b.kids) ||
		!reflect.DeepEqual(a.attrs, b.attrs) || !sameHandlers(a.handlers, b.handlers) {
		return false
	}
	return equalTrees(a.kids, b.kids)
}

// sameHandlers compares handlers by what they do: Go offers no way to tell
// two closures apart.
func sameHandlers(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for key, h := range a {
		other, ok := b[key]
		if !ok || identify(h) != identify(other) {
			return false
		}
	}
	return true
}

func isEmpty(value any) bool {
	return value == nil || value == false
}

// handlerTag records the handler that ran last.
var handlerTag string

func handler(name string) func(Event) {
	return func(Event) { handlerTag = name }
}

func handler0(name string) func() {
	return func() { handlerTag = name }
}

func identify(h any) string {
	handlerTag = ""
	switch h := h.(type) {
	case func(Event):
		h(Event{})
	case func():
		h()
	}
	return handlerTag
}

// checkPatches diffs from into to and fails unless applying the patches to
// a materialized from yields a materialized to.
func checkPatches(t *testing.T, label string, from, to []VNode) {
	t.Helper()
	patches := Diff(from, to)
	got := applyToModel(materializeAll(from), patches)
	if want := materializeAll(to); !equalTrees(got, want) {
		t.Errorf("%s: patching %s into %s with %+v gives %s",
			label, dumpAll(from), dumpAll(to), patches, dumpModel(got))
	}
}

func TestPatchesRebuildTree(t *testing.T) {
	btn := El("button", Props{OnClick(handler("go")), Disabled(false)}, Text("Go"))
	form := El("form", Props{OnSubmit(handler("submit"))},
		El("input", Props{Value("name"), OnInput(handler("type"))}),
		btn,
	)
	cases := []struct {
		name     string
		old, new []VNode
	}{
		{"empty to empty", nil, nil},
		{"empty to tree", nil, []VNode{form}},
		{"tree to empty", []VNode{form}, nil},
		{"text change", []VNode{el("p", Text("a"))}, []VNode{el("p", Text("b"))}},
		{"tag change", []VNode{el("div", Text("a"))}, []VNode{el("span", Text("a"))}},
		{"kind change", []VNode{Text("a")}, []VNode{el("a")}},
		{"nested replacement", []VNode{el("main", el("ul", el("li", Text("1")), el("li", Text("2"))))},
			[]VNode{el("main", el("ol", el("li", Text("1")), el("li", Text("2"))))}},
		{"insert at the front", []VNode{Text("a"), Text("b"), Text("c")}, []VNode{Text("x"), Text("a"), Text("b"), Text("c")}},
		{"remove from the middle", []VNode{el("i"), el("b"), el("u")}, []VNode{el("i"), el("u")}},
		{"fragments", []VNode{Fragment(Text("a"), Fragment(Text("b"))), When(false, Text("c"))},
			[]VNode{Fragment(When(true, Text("a")), Text("B"))}},
		{"props and handlers", []VNode{btn}, []VNode{El("button", Props{OnClick(handler("stop")), Disabled(true)}, Text("Stop"))}},
		{"handlers without attributes", []VNode{el("button", Text("Go"))}, []VNode{btn}},
		{"shared node", []VNode{btn, btn}, []VNode{btn}},
		{"select value", []VNode{El("select", Props{Value("1")}, el("option"), el("option"))},
			[]VNode{El("select", Props{Value("2")}, el("option"), el("option"), el("option"))}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checkPatches(t, "from empty", nil, c.new)
			checkPatches(t, "from old", c.old, c.new)
			checkPatches(t, "back to old", c.new, c.old)
		})
	}
}

func TestDiffUnchangedTreeOnlyRebindsHandlers(t *testing.T) {
	tree := []VNode{
		El("div", Props{Class("c")}, Text("a"), El("button", Props{OnClick(handler("go"))}, Text("Go"))),
		Text("b"),
	}
	want := []Patch{{Kind: patchBind, Path: []int{0, 1}, Node: tree[0].kids[1]}}
	if got := Diff(tree, tree); !reflect.DeepEqual(got, want) {
		t.Fatalf("Diff() of a tree with itself = %+v, want %+v", got, want)
	}
}

func TestPatchesRebuildRandomTrees(t *testing.T) {
	g := &treeGen{r: rand.New(rand.NewPCG(1, 2))}
	for range 300 {
		old := g.list(3)
		for _, new := range [][]VNode{g.list(3), g.mutateList(old)} {
			checkPatches(t, "random", old, new)
			checkPatches(t, "random, from empty", nil, new)
		}
	}
}

type treeGen struct{ r *rand.Rand }

var (
	genTags   = []string{"div", "span", "li"}
	genTexts  = []string{"a", "bb", ""}
	genNames  = []string{"first", "second"}
	genValues = []any{"v", 7, "", int64(9), 2.5}
)

func (g *treeGen) pick(options []string) string {
	return options[g.r.IntN(len(options))]
}

func (g *treeGen) chance(n int) bool {
	return g.r.IntN(n) == 0
}

func (g *treeGen) props() Props {
	props := Props{}
	if g.chance(2) {
		props = append(props, Property{name: "class", value: g.pick(genTexts)})
	}
	if g.chance(2) {
		props = append(props, Property{name: "title", value: g.chance(4)})
	}
	if g.chance(3) {
		props = append(props, Property{name: "tabindex", value: genValues[g.r.IntN(len(genValues))]})
	}
	if g.chance(3) {
		props = append(props, Property{name: "value", value: genValues[g.r.IntN(len(genValues))]})
	}
	if g.chance(3) {
		props = append(props, Property{name: "checked", value: g.chance(2)})
	}
	if g.chance(3) {
		props = append(props, Property{name: "disabled", value: g.chance(2)})
	}
	if g.chance(3) {
		props = append(props, Property{name: "onclick", value: handler(g.pick(genNames))})
	}
	if g.chance(4) {
		props = append(props, Property{name: "oninput", value: handler0(g.pick(genNames))})
	}
	return props
}

func (g *treeGen) node(depth int) VNode {
	switch k := g.r.IntN(8); {
	case depth == 0 || k < 2:
		return Text(g.pick(genTexts))
	case k == 2:
		return Fragment(g.list(depth - 1)...)
	case k == 3:
		return When(g.chance(2), g.node(depth-1))
	default:
		return El(g.pick(genTags), g.props(), g.list(depth-1)...)
	}
}

func (g *treeGen) list(depth int) []VNode {
	nodes := make([]VNode, g.r.IntN(4))
	for i := range nodes {
		nodes[i] = g.node(depth)
	}
	return nodes
}

// mutateList derives a new child list from an old one by keeping, changing,
// dropping and inserting nodes.
func (g *treeGen) mutateList(nodes []VNode) []VNode {
	var out []VNode
	for _, n := range nodes {
		if g.chance(6) {
			continue
		}
		out = append(out, g.mutate(n))
		if g.chance(5) {
			out = append(out, g.node(2))
		}
	}
	return out
}

func (g *treeGen) mutate(v VNode) VNode {
	switch v.kind {
	case kindNone:
		return v
	case kindFragment:
		return Fragment(g.mutateList(v.kids)...)
	}
	switch g.r.IntN(5) {
	case 0:
		return g.node(2)
	case 1:
		return Text(g.pick(genTexts))
	case 2:
		if v.kind == kindText {
			return v
		}
		return El(v.str, g.props(), v.kids...)
	}
	if v.kind == kindText {
		return v
	}
	return El(v.str, v.props, g.mutateList(v.kids)...)
}

func dumpAll(nodes []VNode) string {
	parts := make([]string, len(nodes))
	for i, n := range nodes {
		parts[i] = dump(n)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func dump(n VNode) string {
	switch n.kind {
	case kindNone:
		return "()"
	case kindText:
		return strconv.Quote(n.str)
	case kindFragment:
		return "fragment" + dumpAll(n.kids)
	}
	props := make([]string, 0, len(n.props))
	for _, prop := range n.props {
		key, val := prop.name, prop.value
		if isEventProp(key) {
			props = append(props, key)
			continue
		}
		props = append(props, key+"="+fmt.Sprint(domValue(key, true, val)))
	}
	slices.Sort(props)
	return n.str + "{" + strings.Join(props, " ") + "}" + dumpAll(n.kids)
}

func dumpModel(nodes []*domNode) string {
	parts := make([]string, len(nodes))
	for i, n := range nodes {
		parts[i] = fmt.Sprintf("%d:%s%v%v%v", n.kind, n.str, n.attrs, n.handlers, dumpModel(n.kids))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
