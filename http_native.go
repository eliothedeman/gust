//go:build !(js && wasm)

package gust

import "net/http"

func setFetchMode(*http.Request) {}
