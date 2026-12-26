//go:build js && wasm

package main

import "github.com/eliothedeman/gust"

func main() {
	active := gust.NewSignal(false)
	toggle := func() { active.Set(!active.Get()) }
	gust.Run("#app", func() gust.VNode {
		return view(active.Get(), toggle)
	})
}
