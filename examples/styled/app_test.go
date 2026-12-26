//go:build !(js && wasm)

package main

import (
	"strings"
	"testing"

	"github.com/eliothedeman/gust"
)

func requireStylePatch(t *testing.T, from, to gust.VNode, declarations ...string) {
	t.Helper()
	for _, patch := range gust.Diff([]gust.VNode{from}, []gust.VNode{to}) {
		if patch.Name != "style" {
			continue
		}
		value, ok := patch.Value.(string)
		if !ok {
			t.Fatalf("style patch value = %T (%v), want a serialized string", patch.Value, patch.Value)
		}
		matched := true
		for _, declaration := range declarations {
			if !strings.Contains(value, declaration) {
				matched = false
				break
			}
		}
		if matched {
			return
		}
	}
	t.Fatalf("Diff() did not produce a style patch containing %q", declarations)
}

func TestViewStyleReflectsActiveState(t *testing.T) {
	toggle := func() {}
	inactive := view(false, toggle)
	active := view(true, toggle)
	requireStylePatch(t, inactive, active,
		"background:#dcfce7;",
		"color:#166534;",
		"opacity:1;",
		"transform:translateY(0);",
	)
	requireStylePatch(t, active, inactive,
		"background:#fee2e2;",
		"color:#991b1b;",
		"opacity:0.7;",
		"transform:translateY(4px);",
	)
}
