package gust

// The constructors in this file give static HTML tags a compile-time name.
// They all have the same Props and child semantics as El. Use El directly for
// dynamic or uncommon tag names.

// A returns an <a> element.
func A(props Props, children ...VNode) VNode { return El("a", props, children...) }

// Article returns an <article> element.
func Article(props Props, children ...VNode) VNode {
	return El("article", props, children...)
}

// Br returns a <br> element.
func Br(props Props, children ...VNode) VNode { return El("br", props, children...) }

// Button returns a <button> element.
func Button(props Props, children ...VNode) VNode {
	return El("button", props, children...)
}

// Code returns a <code> element.
func Code(props Props, children ...VNode) VNode { return El("code", props, children...) }

// Div returns a <div> element.
func Div(props Props, children ...VNode) VNode { return El("div", props, children...) }

// Em returns an <em> element.
func Em(props Props, children ...VNode) VNode { return El("em", props, children...) }

// Figcaption returns a <figcaption> element.
func Figcaption(props Props, children ...VNode) VNode {
	return El("figcaption", props, children...)
}

// Figure returns a <figure> element.
func Figure(props Props, children ...VNode) VNode {
	return El("figure", props, children...)
}

// Footer returns a <footer> element.
func Footer(props Props, children ...VNode) VNode {
	return El("footer", props, children...)
}

// Form returns a <form> element.
func Form(props Props, children ...VNode) VNode { return El("form", props, children...) }

// H1 returns an <h1> element.
func H1(props Props, children ...VNode) VNode { return El("h1", props, children...) }

// H2 returns an <h2> element.
func H2(props Props, children ...VNode) VNode { return El("h2", props, children...) }

// H3 returns an <h3> element.
func H3(props Props, children ...VNode) VNode { return El("h3", props, children...) }

// H4 returns an <h4> element.
func H4(props Props, children ...VNode) VNode { return El("h4", props, children...) }

// H5 returns an <h5> element.
func H5(props Props, children ...VNode) VNode { return El("h5", props, children...) }

// H6 returns an <h6> element.
func H6(props Props, children ...VNode) VNode { return El("h6", props, children...) }

// Header returns a <header> element.
func Header(props Props, children ...VNode) VNode {
	return El("header", props, children...)
}

// Hr returns an <hr> element.
func Hr(props Props, children ...VNode) VNode { return El("hr", props, children...) }

// Img returns an <img> element.
func Img(props Props, children ...VNode) VNode { return El("img", props, children...) }

// Input returns an <input> element.
func Input(props Props, children ...VNode) VNode { return El("input", props, children...) }

// Label returns a <label> element.
func Label(props Props, children ...VNode) VNode { return El("label", props, children...) }

// Li returns an <li> element.
func Li(props Props, children ...VNode) VNode { return El("li", props, children...) }

// Main returns a <main> element.
func Main(props Props, children ...VNode) VNode { return El("main", props, children...) }

// Nav returns a <nav> element.
func Nav(props Props, children ...VNode) VNode { return El("nav", props, children...) }

// Ol returns an <ol> element.
func Ol(props Props, children ...VNode) VNode { return El("ol", props, children...) }

// Option returns an <option> element.
func Option(props Props, children ...VNode) VNode {
	return El("option", props, children...)
}

// P returns a <p> element.
func P(props Props, children ...VNode) VNode { return El("p", props, children...) }

// Pre returns a <pre> element.
func Pre(props Props, children ...VNode) VNode { return El("pre", props, children...) }

// Section returns a <section> element.
func Section(props Props, children ...VNode) VNode {
	return El("section", props, children...)
}

// Select returns a <select> element.
func Select(props Props, children ...VNode) VNode {
	return El("select", props, children...)
}

// Span returns a <span> element.
func Span(props Props, children ...VNode) VNode { return El("span", props, children...) }

// Strong returns a <strong> element.
func Strong(props Props, children ...VNode) VNode {
	return El("strong", props, children...)
}

// Textarea returns a <textarea> element.
func Textarea(props Props, children ...VNode) VNode {
	return El("textarea", props, children...)
}

// Time returns a <time> element.
func Time(props Props, children ...VNode) VNode { return El("time", props, children...) }

// Ul returns a <ul> element.
func Ul(props Props, children ...VNode) VNode { return El("ul", props, children...) }
