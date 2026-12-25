package devtools

import (
	"bytes"
	_ "embed"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	// The dev server's own endpoints.
	eventPath  = "/__gust/events"
	reloadPath = "/__gust/reload.js"

	wasmName     = "main.wasm"
	wasmExecName = "wasm_exec.js"

	jsContentType   = "text/javascript; charset=utf-8"
	wasmContentType = "application/wasm"
)

//go:embed reload.js
var reloadJS []byte

// siteHandler serves an app directory as a web root. /main.wasm and
// /wasm_exec.js come from the build artifacts, and index pages are served
// with the reload client injected.
type siteHandler struct {
	appDir    string
	artifacts string // directory holding main.wasm and wasm_exec.js
	hub       *hub
	shell     Shell // page shell for files the app directory does not provide
}

func newSiteHandler(appDir, artifacts string, h *hub, shell Shell) http.Handler {
	return &siteHandler{appDir: appDir, artifacts: artifacts, hub: h, shell: shell}
}

func (s *siteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.URL.Path {
	case eventPath:
		s.hub.serve(w, r)
	case reloadPath:
		w.Header().Set("Content-Type", jsContentType)
		s.serveBytes(w, r, "reload.js", reloadJS)
	case "/" + wasmName:
		w.Header().Set("Content-Type", wasmContentType)
		s.serveFile(w, r, filepath.Join(s.artifacts, wasmName), wasmName)
	case "/" + wasmExecName:
		w.Header().Set("Content-Type", jsContentType)
		s.serveFile(w, r, filepath.Join(s.artifacts, wasmExecName), wasmExecName)
	default:
		s.serveAppFile(w, r)
	}
}

// serveAppFile serves a file out of the app directory. A directory is served
// through its index.html, under a URL ending in "/" so that relative links
// in the page resolve against it.
func (s *siteHandler) serveAppFile(w http.ResponseWriter, r *http.Request) {
	name, ok := assetName(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	target := filepath.Join(s.appDir, filepath.FromSlash(name))
	if info, err := os.Stat(target); err == nil && info.IsDir() {
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
			return
		}
		name = path.Join(name, "index.html")
		target = filepath.Join(s.appDir, filepath.FromSlash(name))
	}
	if _, err := os.Stat(target); err != nil {
		if !os.IsNotExist(err) {
			http.NotFound(w, r)
			return
		}
		s.serveGenerated(w, r, name)
		return
	}
	s.serveFile(w, r, target, name)
}

// serveGenerated answers for the app-level index.html and boot.js when the
// app directory does not have them. Nested pages are never generated: a
// directory without its own index.html stays a 404.
func (s *siteHandler) serveGenerated(w http.ResponseWriter, r *http.Request, name string) {
	switch name {
	case "index.html":
		s.serveBytes(w, r, "index.html", injectReloadScript(s.shell.indexHTML(s.appDir)))
	case "boot.js":
		w.Header().Set("Content-Type", jsContentType)
		s.serveBytes(w, r, "boot.js", defaultBoot())
	default:
		http.NotFound(w, r)
	}
}

// serveFile serves a file from disk. Index pages get the reload client
// injected; nothing is written back to disk.
func (s *siteHandler) serveFile(w http.ResponseWriter, r *http.Request, target, name string) {
	f, err := os.Open(target)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if path.Base(name) == "index.html" {
		body, err := io.ReadAll(f)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.serveBytes(w, r, "index.html", injectReloadScript(body))
		return
	}
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func (s *siteHandler) serveBytes(w http.ResponseWriter, r *http.Request, name string, body []byte) {
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}

// assetName maps a URL path onto a file name relative to the app directory,
// with "/" naming index.html. ok is false for paths that can never name an
// asset: hidden entries, Go sources, editor scratch files and the build
// output are not served, nor is anything outside the app directory.
func assetName(urlPath string) (name string, ok bool) {
	if urlPath == "/" {
		return "index.html", true
	}
	elements := strings.Split(strings.TrimPrefix(path.Clean("/"+urlPath), "/"), "/")
	for _, elem := range elements {
		if !isAsset(elem) || elem == defaultOutDir || strings.Contains(elem, `\`) {
			return "", false
		}
	}
	return strings.Join(elements, "/"), true
}
