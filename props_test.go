package gust

import "testing"

func TestTypedPropsPreservePresenceAndCustomAttributes(t *testing.T) {
	props := Props{
		Value(""),
		Checked(false),
		Disabled(true),
		Attr("data-n", 7),
		AriaPressed(false),
	}
	if len(props) != 5 {
		t.Fatalf("len(Props) = %d, want 5", len(props))
	}
	for _, test := range []struct {
		name string
		want any
	}{
		{"value", ""},
		{"checked", false},
		{"disabled", true},
		{"data-n", 7},
		{"aria-pressed", false},
	} {
		prop, ok := props.get(test.name)
		if !ok || prop.value != test.want {
			t.Errorf("property %q = %+v, %v; want %#v, true", test.name, prop, ok, test.want)
		}
	}
	if _, ok := props.get("title"); ok {
		t.Fatal("an omitted property is present")
	}
}

func TestTypedEventConstructorsAcceptBothHandlerForms(t *testing.T) {
	props := Props{
		OnClick(func() {}),
		OnInput(func(Event) {}),
		OnChange(func() {}),
		OnSubmit(func(Event) {}),
		OnKeyDown(func() {}),
		OnKeyUp(func(Event) {}),
	}
	node := El("div", props)
	if !node.hasEvents {
		t.Fatal("typed event properties did not mark the node as having events")
	}
	for _, name := range []string{"onclick", "oninput", "onchange", "onsubmit", "onkeydown", "onkeyup"} {
		prop, ok := node.props.get(name)
		if !ok {
			t.Errorf("missing %s", name)
			continue
		}
		switch prop.value.(type) {
		case func(), func(Event):
		default:
			t.Errorf("%s has handler type %T", name, prop.value)
		}
	}
}

func TestTypedValueAcceptsNumbers(t *testing.T) {
	props := Props{Value(1.5), TabIndex(int64(2)), Step(0.5)}
	for _, name := range []string{"value", "tabindex", "step"} {
		if _, ok := props.get(name); !ok {
			t.Errorf("missing numeric property %s", name)
		}
	}
}

func TestTypedValueEmptyIsNotOmitted(t *testing.T) {
	old := []VNode{El("input", Props{Value("before")})}
	empty := Diff(old, []VNode{El("input", Props{Value("")})})
	if len(empty) != 1 || empty[0].Kind != patchAttr || empty[0].Name != "value" || empty[0].Value != "" {
		t.Fatalf("explicit empty value patches = %+v, want one value patch containing empty string", empty)
	}
	omitted := Diff(old, []VNode{El("input", nil)})
	if len(omitted) != 1 || omitted[0].Kind != patchAttr || omitted[0].Name != "value" || omitted[0].Value != nil {
		t.Fatalf("omitted value patches = %+v, want one unmanaged value patch", omitted)
	}
}
