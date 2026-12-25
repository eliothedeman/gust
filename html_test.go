package gust

import "testing"

func TestTypedElementConstructors(t *testing.T) {
	constructors := []struct {
		tag string
		fn  func(Props, ...VNode) VNode
	}{
		{"a", A}, {"article", Article}, {"br", Br}, {"button", Button},
		{"code", Code}, {"div", Div}, {"em", Em}, {"figcaption", Figcaption},
		{"figure", Figure}, {"footer", Footer}, {"form", Form}, {"h1", H1},
		{"h2", H2}, {"h3", H3}, {"h4", H4}, {"h5", H5}, {"h6", H6},
		{"header", Header}, {"hr", Hr}, {"img", Img}, {"input", Input},
		{"label", Label}, {"li", Li}, {"main", Main}, {"nav", Nav},
		{"ol", Ol}, {"option", Option}, {"p", P}, {"pre", Pre},
		{"section", Section}, {"select", Select}, {"span", Span},
		{"strong", Strong}, {"textarea", Textarea}, {"time", Time}, {"ul", Ul},
	}
	for _, constructor := range constructors {
		t.Run(constructor.tag, func(t *testing.T) {
			props := Props{Attr("data-constructor", constructor.tag)}
			got := constructor.fn(props)
			if got.kind != kindEl || got.str != constructor.tag {
				t.Fatalf("constructor produced kind %v, tag %q; want element %q", got.kind, got.str, constructor.tag)
			}
			prop, ok := got.props.get("data-constructor")
			if !ok || prop.value != constructor.tag {
				t.Fatalf("props were not preserved: %+v", got.props)
			}
		})
	}
}

func TestTypedElementConstructorPreservesChildrenAndEvents(t *testing.T) {
	clicked := false
	got := Div(nil,
		Fragment(Text("a"), When(false, Text("hidden"))),
		Button(Props{OnClick(func() { clicked = true })}, Text("b")),
	)
	if got.str != "div" || len(got.kids) != 2 {
		t.Fatalf("Div children = %+v, want two flattened children", got.kids)
	}
	button := got.kids[1]
	if button.str != "button" || !button.hasEvents {
		t.Fatalf("Button = %+v, want an element with events", button)
	}
	prop, ok := button.props.get("onclick")
	if !ok {
		t.Fatal("Button lost its onclick property")
	}
	prop.value.(func())()
	if !clicked {
		t.Fatal("Button did not preserve its event handler")
	}
}

func TestElRemainsAvailableForDynamicTags(t *testing.T) {
	tag := "custom-element"
	got := El(tag, nil)
	if got.str != tag {
		t.Fatalf("El tag = %q, want %q", got.str, tag)
	}
}
