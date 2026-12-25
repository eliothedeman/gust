package gust

// AttributeValue is the set of values accepted for an HTML attribute. It is a
// constraint for generic property constructors, not a runtime interface.
type AttributeValue interface {
	string | bool | int | int64 | float64
}

// Number is the set of numeric values accepted by numeric property
// constructors.
type Number interface {
	int | int64 | float64
}

// ValueType is the set of values accepted by Value.
type ValueType interface {
	string | int | int64 | float64
}

// Handler is the constraint accepted by event property constructors. Both
// func() and func(Event) are supported.
type Handler interface {
	func() | func(Event)
}

// Property is one typed element property. Its fields are private so callers
// use constructors such as Class, Value, Attr, and OnClick rather than
// pairing an arbitrary name with an arbitrary value.
type Property struct {
	name  string
	value any
}

// Props is a collection of typed element properties. Unlike a map, every
// entry has a constructor that checks its value type at compile time. Nil and
// empty Props both mean that no properties are managed.
//
// Presence is explicit: Value("") is different from omitting Value, and
// Checked(false) is different from omitting Checked during construction.
type Props []Property

// get returns the property with name. El rejects duplicate names, so a
// validated Props contains at most one match.
func (p Props) get(name string) (Property, bool) {
	for _, prop := range p {
		if prop.name == name {
			return prop, true
		}
	}
	return Property{}, false
}

func attribute(name string, value any) Property {
	return Property{name: name, value: value}
}

// Attr constructs a custom attribute, including ARIA and data attributes.
// Common attributes have named constructors such as Class and AriaLabel.
// The name is necessarily dynamic; the value type is checked at compile time.
func Attr[T AttributeValue](name string, value T) Property {
	return attribute(name, value)
}

// Class constructs a class attribute.
func Class(value string) Property { return attribute("class", value) }

// ID constructs an id attribute.
func ID(value string) Property { return attribute("id", value) }

// Style constructs a style attribute.
func Style(value string) Property { return attribute("style", value) }

// Href constructs an href attribute.
func Href(value string) Property { return attribute("href", value) }

// Title constructs a title attribute.
func Title(value string) Property { return attribute("title", value) }

// Type constructs a type attribute.
func Type(value string) Property { return attribute("type", value) }

// Placeholder constructs a placeholder attribute.
func Placeholder(value string) Property { return attribute("placeholder", value) }

// Role constructs a role attribute.
func Role(value string) Property { return attribute("role", value) }

// AriaLabel constructs an aria-label attribute.
func AriaLabel(value string) Property { return attribute("aria-label", value) }

// AriaLive constructs an aria-live attribute.
func AriaLive(value string) Property { return attribute("aria-live", value) }

// AriaLabelledBy constructs an aria-labelledby attribute.
func AriaLabelledBy(value string) Property { return attribute("aria-labelledby", value) }

// AriaHidden constructs an aria-hidden attribute.
func AriaHidden[T AttributeValue](value T) Property { return attribute("aria-hidden", value) }

// AriaPressed constructs an aria-pressed attribute.
func AriaPressed[T AttributeValue](value T) Property { return attribute("aria-pressed", value) }

// AutoComplete constructs an autocomplete attribute.
func AutoComplete(value string) Property { return attribute("autocomplete", value) }

// Name constructs a name attribute.
func Name(value string) Property { return attribute("name", value) }

// For constructs a for attribute.
func For(value string) Property { return attribute("for", value) }

// Rel constructs a rel attribute.
func Rel(value string) Property { return attribute("rel", value) }

// Target constructs a target attribute.
func Target(value string) Property { return attribute("target", value) }

// Alt constructs an alt attribute.
func Alt(value string) Property { return attribute("alt", value) }

// Src constructs a src attribute.
func Src(value string) Property { return attribute("src", value) }

// Hidden constructs a hidden attribute.
func Hidden(value bool) Property { return attribute("hidden", value) }

// Checked constructs the checked DOM property.
func Checked(value bool) Property { return attribute("checked", value) }

// Disabled constructs the disabled DOM property.
func Disabled(value bool) Property { return attribute("disabled", value) }

// Value constructs the controlled value DOM property. Numeric values are
// formatted using the same rules as other numeric attributes.
func Value[T ValueType](value T) Property { return attribute("value", value) }

// TabIndex constructs a tabindex attribute.
func TabIndex[T Number](value T) Property { return attribute("tabindex", value) }

// Min constructs a min attribute.
func Min[T Number](value T) Property { return attribute("min", value) }

// Max constructs a max attribute.
func Max[T Number](value T) Property { return attribute("max", value) }

// Step constructs a step attribute.
func Step[T Number](value T) Property { return attribute("step", value) }

// MaxLength constructs a maxlength attribute.
func MaxLength[T Number](value T) Property { return attribute("maxlength", value) }

// Width constructs a width attribute.
func Width[T Number](value T) Property { return attribute("width", value) }

// Height constructs a height attribute.
func Height[T Number](value T) Property { return attribute("height", value) }

func eventProperty[H Handler](name string, handler H) Property {
	return Property{name: name, value: handler}
}

// OnClick constructs an onclick handler.
func OnClick[H Handler](handler H) Property { return eventProperty("onclick", handler) }

// OnInput constructs an oninput handler.
func OnInput[H Handler](handler H) Property { return eventProperty("oninput", handler) }

// OnChange constructs an onchange handler.
func OnChange[H Handler](handler H) Property { return eventProperty("onchange", handler) }

// OnSubmit constructs an onsubmit handler.
func OnSubmit[H Handler](handler H) Property { return eventProperty("onsubmit", handler) }

// OnKeyDown constructs an onkeydown handler.
func OnKeyDown[H Handler](handler H) Property { return eventProperty("onkeydown", handler) }

// OnKeyUp constructs an onkeyup handler.
func OnKeyUp[H Handler](handler H) Property { return eventProperty("onkeyup", handler) }
