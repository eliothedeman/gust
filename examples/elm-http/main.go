//go:build js && wasm

package main

import "github.com/eliothedeman/gust"

func main() {
	gust.RunProgram("#app", newProgram())
}
