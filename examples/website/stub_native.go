//go:build !(js && wasm)

// Command website is the public demo site for Gust. The real page runs as
// WebAssembly; this stub keeps native builds, vet and tests happy.
package main

func main() {}
