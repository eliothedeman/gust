//go:build js && wasm

package gust

import "net/http"

// Go's Wasm transport maps this private header to the Fetch API mode and
// removes it before sending the request. The examples run their API on a
// separate local port, so explicitly allow CORS rather than relying on
// browser defaults.
func setFetchMode(req *http.Request) {
	req.Header.Set("js.fetch:mode", "cors")
}
