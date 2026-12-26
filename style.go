package gust

import "strings"

// StyleValue is the set of values accepted by Style and RegisterClass. A
// string is passed through unchanged; a CSSStyle is serialized into a
// declaration list.
type StyleValue interface {
	string | CSSStyle
}

// Style constructs an inline style attribute. Use CSSStyle for typed Go
// declarations, or a string for uncommon properties and complete custom CSS.
func Style[T StyleValue](value T) Property {
	return attribute("style", styleText(value))
}

func styleText[T StyleValue](value T) string {
	if raw, ok := any(value).(string); ok {
		return raw
	}
	return any(value).(CSSStyle).String()
}

// CSSStyle describes common inline CSS declarations with typed Go field names.
// Empty fields are omitted. String returns declarations in a fixed order so
// equal styles produce equal property values across renders.
//
// CSSStyle itself serializes inline declarations, not selectors or complete
// stylesheets. RegisterClass installs named class rules using these
// declarations at mount. Use Style with a string for properties not
// represented here or other custom declarations. Pseudo-classes, media
// queries, and global selectors still require a stylesheet. Existing
// stylesheets can be used alongside these declarations.
type CSSStyle struct {
	Display  string
	Position string
	Top      string
	Right    string
	Bottom   string
	Left     string
	ZIndex   string

	Width     string
	Height    string
	MinWidth  string
	MaxWidth  string
	MinHeight string
	MaxHeight string
	BoxSizing string
	Overflow  string
	OverflowX string
	OverflowY string

	Margin        string
	MarginTop     string
	MarginRight   string
	MarginBottom  string
	MarginLeft    string
	Padding       string
	PaddingTop    string
	PaddingRight  string
	PaddingBottom string
	PaddingLeft   string

	Flex                string
	FlexDirection       string
	FlexWrap            string
	JustifyContent      string
	AlignItems          string
	AlignContent        string
	AlignSelf           string
	Gap                 string
	RowGap              string
	ColumnGap           string
	GridTemplateColumns string
	GridTemplateRows    string
	GridColumn          string
	GridRow             string

	Color           string
	Background      string
	BackgroundColor string
	Font            string
	FontFamily      string
	FontSize        string
	FontWeight      string
	FontStyle       string
	LineHeight      string
	LetterSpacing   string
	TextAlign       string
	TextDecoration  string
	TextTransform   string
	WhiteSpace      string

	Border          string
	BorderRadius    string
	BoxShadow       string
	Opacity         string
	Transform       string
	TransformOrigin string
	Transition      string
	Cursor          string
	ObjectFit       string
	ObjectPosition  string
}

// String serializes the non-empty declarations as an inline style attribute.
// The trailing semicolon is intentional and makes each declaration unambiguous.
func (s CSSStyle) String() string {
	var b strings.Builder
	writeStyle(&b, "display", s.Display)
	writeStyle(&b, "position", s.Position)
	writeStyle(&b, "top", s.Top)
	writeStyle(&b, "right", s.Right)
	writeStyle(&b, "bottom", s.Bottom)
	writeStyle(&b, "left", s.Left)
	writeStyle(&b, "z-index", s.ZIndex)
	writeStyle(&b, "width", s.Width)
	writeStyle(&b, "height", s.Height)
	writeStyle(&b, "min-width", s.MinWidth)
	writeStyle(&b, "max-width", s.MaxWidth)
	writeStyle(&b, "min-height", s.MinHeight)
	writeStyle(&b, "max-height", s.MaxHeight)
	writeStyle(&b, "box-sizing", s.BoxSizing)
	writeStyle(&b, "overflow", s.Overflow)
	writeStyle(&b, "overflow-x", s.OverflowX)
	writeStyle(&b, "overflow-y", s.OverflowY)
	writeStyle(&b, "margin", s.Margin)
	writeStyle(&b, "margin-top", s.MarginTop)
	writeStyle(&b, "margin-right", s.MarginRight)
	writeStyle(&b, "margin-bottom", s.MarginBottom)
	writeStyle(&b, "margin-left", s.MarginLeft)
	writeStyle(&b, "padding", s.Padding)
	writeStyle(&b, "padding-top", s.PaddingTop)
	writeStyle(&b, "padding-right", s.PaddingRight)
	writeStyle(&b, "padding-bottom", s.PaddingBottom)
	writeStyle(&b, "padding-left", s.PaddingLeft)
	writeStyle(&b, "flex", s.Flex)
	writeStyle(&b, "flex-direction", s.FlexDirection)
	writeStyle(&b, "flex-wrap", s.FlexWrap)
	writeStyle(&b, "justify-content", s.JustifyContent)
	writeStyle(&b, "align-items", s.AlignItems)
	writeStyle(&b, "align-content", s.AlignContent)
	writeStyle(&b, "align-self", s.AlignSelf)
	writeStyle(&b, "gap", s.Gap)
	writeStyle(&b, "row-gap", s.RowGap)
	writeStyle(&b, "column-gap", s.ColumnGap)
	writeStyle(&b, "grid-template-columns", s.GridTemplateColumns)
	writeStyle(&b, "grid-template-rows", s.GridTemplateRows)
	writeStyle(&b, "grid-column", s.GridColumn)
	writeStyle(&b, "grid-row", s.GridRow)
	writeStyle(&b, "color", s.Color)
	writeStyle(&b, "background", s.Background)
	writeStyle(&b, "background-color", s.BackgroundColor)
	writeStyle(&b, "font", s.Font)
	writeStyle(&b, "font-family", s.FontFamily)
	writeStyle(&b, "font-size", s.FontSize)
	writeStyle(&b, "font-weight", s.FontWeight)
	writeStyle(&b, "font-style", s.FontStyle)
	writeStyle(&b, "line-height", s.LineHeight)
	writeStyle(&b, "letter-spacing", s.LetterSpacing)
	writeStyle(&b, "text-align", s.TextAlign)
	writeStyle(&b, "text-decoration", s.TextDecoration)
	writeStyle(&b, "text-transform", s.TextTransform)
	writeStyle(&b, "white-space", s.WhiteSpace)
	writeStyle(&b, "border", s.Border)
	writeStyle(&b, "border-radius", s.BorderRadius)
	writeStyle(&b, "box-shadow", s.BoxShadow)
	writeStyle(&b, "opacity", s.Opacity)
	writeStyle(&b, "transform", s.Transform)
	writeStyle(&b, "transform-origin", s.TransformOrigin)
	writeStyle(&b, "transition", s.Transition)
	writeStyle(&b, "cursor", s.Cursor)
	writeStyle(&b, "object-fit", s.ObjectFit)
	writeStyle(&b, "object-position", s.ObjectPosition)
	return b.String()
}

func writeStyle(b *strings.Builder, name, value string) {
	if value == "" {
		return
	}
	b.WriteString(name)
	b.WriteByte(':')
	b.WriteString(value)
	b.WriteByte(';')
}

func cssUnit[T Number](value T, unit string) string {
	return valueText(value) + unit
}

// Px formats a number as a pixel length.
func Px[T Number](value T) string { return cssUnit(value, "px") }

// Rem formats a number as a root-em length.
func Rem[T Number](value T) string { return cssUnit(value, "rem") }

// EmUnit formats a number as an em length. The name avoids the Em element
// constructor.
func EmUnit[T Number](value T) string { return cssUnit(value, "em") }

// Percent formats a number as a percentage.
func Percent[T Number](value T) string { return cssUnit(value, "%") }
