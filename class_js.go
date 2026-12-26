//go:build js && wasm

package gust

import "syscall/js"

const classStyleSelector = "style[data-gust-classes]"

// installRegisteredClasses seals the init-time registry and installs its rules
// once the document is available. Mount calls this after resolving its root,
// so registration never needs to touch the DOM during package init.
func installRegisteredClasses(doc js.Value) {
	css := sealRegisteredClasses()
	if css == "" {
		return
	}

	parent := doc.Get("head")
	if parent.IsNull() || parent.IsUndefined() {
		parent = doc.Get("documentElement")
	}
	style := doc.Call("querySelector", classStyleSelector)
	if style.IsNull() || style.IsUndefined() {
		style = doc.Call("createElement", "style")
		style.Call("setAttribute", "data-gust-classes", "")
		style.Set("textContent", css)
		parent.Call("appendChild", style)
		return
	}
	style.Set("textContent", css)
}
