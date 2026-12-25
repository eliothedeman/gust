package gust

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestElFlattensFragments(t *testing.T) {
	a, b, c := Text("a"), el("b"), el("c", Text("d"))
	got := El("div", nil, a, Fragment(b, Fragment(c, Fragment())), When(false, Text("no")), VNode{})
	want := []VNode{a, b, c}
	if !reflect.DeepEqual(got.kids, want) {
		t.Fatalf("El children = %s, want %s", dumpAll(got.kids), dumpAll(want))
	}
}

func TestElKeepsEverythingElse(t *testing.T) {
	empty := Text("")
	br := el("br")
	got := El("p", nil, empty, br)
	if !reflect.DeepEqual(got.kids, []VNode{empty, br}) {
		t.Fatalf("El children = %s, want an empty text node and a br", dumpAll(got.kids))
	}
	if got.str != "p" || got.kind != kindEl || got.props != nil {
		t.Fatalf("El built %+v", got)
	}
}

func TestFragmentFlattensFragments(t *testing.T) {
	a, b := Text("a"), el("b")
	got := Fragment(a, Fragment(b, Fragment()), When(false, el("i")))
	if got.kind != kindFragment || !reflect.DeepEqual(got.kids, []VNode{a, b}) {
		t.Fatalf("Fragment children = %s, want %s", dumpAll(got.kids), dumpAll([]VNode{a, b}))
	}
	if empty := Fragment(); empty.kids != nil {
		t.Fatalf("Fragment() children = %s, want none", dumpAll(empty.kids))
	}
}

func TestRootListFlattensRoot(t *testing.T) {
	a, b := Text("a"), el("b")
	cases := []struct {
		name string
		root VNode
		want []VNode
	}{
		{"element", a, []VNode{a}},
		{"fragment", Fragment(a, Fragment(b, When(false, el("i")))), []VNode{a, b}},
		{"empty fragment", Fragment(), nil},
		{"nothing", When(false, a), nil},
		{"zero value", VNode{}, nil},
	}
	for _, c := range cases {
		if got := rootList(c.root); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: root children = %s, want %s", c.name, dumpAll(got), dumpAll(c.want))
		}
	}
}

func TestMapKeepsOrder(t *testing.T) {
	got := Map([]int{3, 1, 2}, func(i int) VNode { return Text(strconv.Itoa(i)) })
	want := []VNode{Text("3"), Text("1"), Text("2")}
	if got.kind != kindFragment || !reflect.DeepEqual(got.kids, want) {
		t.Fatalf("Map children = %s, want %s", dumpAll(got.kids), dumpAll(want))
	}
	if none := Map([]int(nil), func(int) VNode { return el("div") }); len(none.kids) != 0 {
		t.Fatalf("Map over an empty slice = %s, want nothing", dumpAll(none.kids))
	}
}

func TestElAcceptsEveryPropKind(t *testing.T) {
	El("input", Props{
		"class": "x", "id": "i", "style": "color: red", "type": "checkbox",
		"aria-label": "y", "data-n": 1, "title": int64(2), "placeholder": 0.5,
		"disabled": true, "checked": false, "value": "v",
		"onclick": func(Event) {}, "oninput": func() {},
	})
}

func TestElPanicsOnBadInput(t *testing.T) {
	cases := []struct {
		name  string
		props Props
		want  string
	}{
		{"unknown event", Props{"onmouseover": func() {}}, `unsupported event property "onmouseover"`},
		{"on alone", Props{"on": func() {}}, `unsupported event property "on"`},
		{"handler is a string", Props{"onclick": "alert(1)"}, `property "onclick" needs func(Event) or func(), got string`},
		{"handler is nil", Props{"onclick": nil}, `property "onclick" needs func(Event) or func(), got <nil>`},
		{"handler has the wrong signature", Props{"onclick": func(int) {}}, `property "onclick" needs func(Event) or func(), got func(int)`},
		{"empty name", Props{"": "x"}, "property name must not be empty"},
		{"value is a bool", Props{"value": true}, `property "value" needs a string or a number, got bool`},
		{"checked is a string", Props{"checked": "on"}, `property "checked" needs bool, got string`},
		{"disabled is a number", Props{"disabled": 1}, `property "disabled" needs bool, got int`},
		{"attribute is nil", Props{"title": nil}, `property "title" needs string, bool, int, int64 or float64, got <nil>`},
		{"attribute is a float32", Props{"step": float32(1)}, `property "step" needs string, bool, int, int64 or float64, got float32`},
	}
	for _, c := range cases {
		got := recoverText(func() { El("input", c.props) })
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: El panicked with %q, want it to contain %q", c.name, got, c.want)
		}
	}
	if got := recoverText(func() { El("", nil) }); got != "gust: El: tag must not be empty" {
		t.Errorf("El(\"\") panicked with %q", got)
	}
}

func recoverText(fn func()) (text string) {
	defer func() { text = fmt.Sprint(recover()) }()
	fn()
	return ""
}
