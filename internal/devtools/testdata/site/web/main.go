//go:build js && wasm

package main

import (
	"syscall/js"

	"example.com/site/lib"
)

func main() {
	js.Global().Get("document").Get("body").Set("innerText", lib.Title)
	select {} // keep the Go runtime alive for the lifetime of the page
}
