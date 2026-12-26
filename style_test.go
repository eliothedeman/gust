package gust

import "testing"

func TestCSSStyleSerializesDeclarationsInFixedOrder(t *testing.T) {
	style := CSSStyle{
		Display:   "flex",
		Width:     Percent(50),
		MarginTop: Rem(1.5),
		Padding:   Px(24),
		Gap:       Px(12),
		Color:     "#17233c",
		ZIndex:    "2",
	}
	want := "display:flex;z-index:2;width:50%;margin-top:1.5rem;padding:24px;gap:12px;color:#17233c;"
	if got := style.String(); got != want {
		t.Fatalf("CSSStyle.String() = %q, want %q", got, want)
	}
	if got := (CSSStyle{}).String(); got != "" {
		t.Fatalf("empty CSSStyle.String() = %q, want empty", got)
	}
}

func TestStyleAcceptsRawAndTypedValues(t *testing.T) {
	raw := El("div", Props{Style("color: red")})
	typed := El("div", Props{Style(CSSStyle{Color: "red", Display: "block"})})
	rawProp, ok := raw.props.get("style")
	if !ok || rawProp.value != "color: red" {
		t.Fatalf("raw style = %+v, %v; want unchanged string", rawProp, ok)
	}
	typedProp, ok := typed.props.get("style")
	if !ok || typedProp.value != "display:block;color:red;" {
		t.Fatalf("typed style = %+v, %v; want serialized declarations", typedProp, ok)
	}
}

func TestTypedStyleDiffsAsOneInlineProperty(t *testing.T) {
	old := []VNode{El("div", Props{Style(CSSStyle{Display: "block", Color: "red"})})}
	new := []VNode{El("div", Props{Style(CSSStyle{Display: "flex", Color: "red"})})}
	patches := Diff(old, new)
	if len(patches) != 1 || patches[0].Kind != patchAttr || patches[0].Name != "style" || patches[0].Value != "display:flex;color:red;" {
		t.Fatalf("style patches = %+v, want one serialized style patch", patches)
	}
	if same := Diff(new, new); len(same) != 0 {
		t.Fatalf("identical typed styles produced patches: %+v", same)
	}
}

func TestEmptyTypedStyleCanClearRawStyle(t *testing.T) {
	old := []VNode{El("div", Props{Style("color: red")})}
	new := []VNode{El("div", Props{Style(CSSStyle{})})}
	patches := Diff(old, new)
	if len(patches) != 1 || patches[0].Name != "style" || patches[0].Value != "" {
		t.Fatalf("empty typed style patches = %+v, want an explicit empty style", patches)
	}
}

func TestStyleUnitHelpers(t *testing.T) {
	tests := []struct {
		got  string
		want string
	}{
		{Px(12), "12px"},
		{Px(1.5), "1.5px"},
		{Rem(2), "2rem"},
		{EmUnit(0.5), "0.5em"},
		{Percent(50), "50%"},
		{Percent(int64(25)), "25%"},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("unit helper = %q, want %q", test.got, test.want)
		}
	}
}
