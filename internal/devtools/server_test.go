package devtools

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eliothedeman/check"
)

// newTestSite writes a small app with build artifacts and serves it.
func newTestSite(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"index.html":                      "<html><body>root</body></html>",
		"boot.js":                         "on disk boot",
		"page.html":                       "<html><body>page</body></html>",
		"style.css":                       "body{}",
		"docs/index.html":                 "<html><body>docs</body></html>",
		"main.go":                         "package main",
		".hidden/secret":                  "x",
		"dist/old.html":                   "<html><body>old</body></html>",
		"notes.txt~":                      "x",
		artifactsDir + "/" + wasmName:     "\x00asm\x01\x00\x00\x00",
		artifactsDir + "/" + wasmExecName: "class Go {}",
	})
	srv := httptest.NewServer(newSiteHandler(appDir, filepath.Join(appDir, artifactsDir), newHub(0), Shell{Title: "Test Site"}))
	t.Cleanup(srv.Close)
	return srv, appDir
}

// newGeneratedSite writes an app with no index.html or boot.js of its own and
// serves it with the given shell configuration.
func newGeneratedSite(t *testing.T, shell Shell) (*httptest.Server, string) {
	t.Helper()
	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"style.css":                       "body{}",
		"favicon.svg":                     "<svg/>",
		"assets/logo.svg":                 "<svg/>",
		"sub/asset.txt":                   "x",
		"main.go":                         "package main",
		".hidden/secret":                  "x",
		"dist/old.html":                   "<html><body>old</body></html>",
		"notes.txt~":                      "x",
		artifactsDir + "/" + wasmName:     "\x00asm\x01\x00\x00\x00",
		artifactsDir + "/" + wasmExecName: "class Go {}",
	})
	srv := httptest.NewServer(newSiteHandler(appDir, filepath.Join(appDir, artifactsDir), newHub(0), shell))
	t.Cleanup(srv.Close)
	return srv, appDir
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// response is what the tests look at in an HTTP response.
type response struct {
	status      int
	contentType string
	body        string
}

// get requests url. Every dev server response must opt out of caching.
func get(t *testing.T, url string) response {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("%s: Cache-Control %q, want no-store", url, got)
	}
	return response{status: res.StatusCode, contentType: res.Header.Get("Content-Type"), body: string(body)}
}

// mustContain fails the test when sub is not in s.
func mustContain(t *testing.T, s, sub string) {
	t.Helper()
	if !strings.Contains(s, sub) {
		t.Fatalf("%q does not contain %q", s, sub)
	}
}

func TestSiteServesIndexWithReloadClient(t *testing.T) {
	defer recoverCheck(t)
	srv, appDir := newTestSite(t)
	for _, path := range []string{"/", "/index.html", "/docs/", "/docs/index.html"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		check.Eq(res.StatusCode, http.StatusOK, path)
		check.Eq(res.Header.Get("Content-Type"), "text/html; charset=utf-8", path)
		want := "<html><body>"
		switch path {
		case "/", "/index.html":
			want += "root"
		default:
			want += "docs"
		}
		check.Eq(string(body), want+reloadTag+"</body></html>", path)
	}

	// Injection happens in the response only.
	onDisk, err := os.ReadFile(filepath.Join(appDir, "index.html"))
	check.Nil(err)
	check.SliceEq(onDisk, []byte("<html><body>root</body></html>"))
}

func TestSiteServesOtherFilesUnchanged(t *testing.T) {
	defer recoverCheck(t)
	srv, _ := newTestSite(t)
	for path, want := range map[string]string{
		"/boot.js":          "on disk boot",
		"/page.html":        "<html><body>page</body></html>",
		"/style.css":        "body{}",
		"/wasm_exec.js":     "class Go {}",
		"/__gust/reload.js": string(reloadJS),
	} {
		res := get(t, srv.URL+path)
		check.Eq(res.status, http.StatusOK, path)
		check.Eq(res.body, want, path)
		switch path {
		case "/style.css":
			check.Eq(res.contentType, "text/css; charset=utf-8", path)
		case "/boot.js", "/wasm_exec.js", "/__gust/reload.js":
			check.Eq(res.contentType, jsContentType, path)
		}
	}
}

func TestSiteServesWasmArtifact(t *testing.T) {
	defer recoverCheck(t)
	srv, _ := newTestSite(t)
	res := get(t, srv.URL+"/"+wasmName)
	check.Eq(res.status, http.StatusOK)
	check.Eq(res.contentType, wasmContentType)
	check.Eq(res.body, "\x00asm\x01\x00\x00\x00")
}

func TestSiteServesNothingBeforeFirstBuild(t *testing.T) {
	defer recoverCheck(t)
	h := newHub(0)
	srv := httptest.NewServer(newSiteHandler(t.TempDir(), filepath.Join(t.TempDir(), artifactsDir), h, Shell{}))
	t.Cleanup(srv.Close)
	for _, path := range []string{"/" + wasmName, "/" + wasmExecName} {
		res, err := http.Get(srv.URL + path)
		check.Nil(err)
		res.Body.Close()
		check.Eq(res.StatusCode, http.StatusNotFound, path)
	}
}

func TestSiteRefusesNonAssets(t *testing.T) {
	defer recoverCheck(t)
	srv, _ := newTestSite(t)
	for _, path := range []string{
		"/main.go",
		"/.hidden/secret",
		"/.gust/main.wasm",
		"/dist/old.html",
		"/notes.txt~",
		"/../go.mod",
		"/%2e%2e/go.mod",
		"/__gust/unknown",
		"/missing.js",
	} {
		res, err := http.Get(srv.URL + path)
		check.Nil(err, path)
		res.Body.Close()
		check.Eq(res.StatusCode, http.StatusNotFound, path)
	}
}

func TestSiteRedirectsDirectoriesToSlash(t *testing.T) {
	defer recoverCheck(t)
	srv, _ := newTestSite(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Get(srv.URL + "/docs")
	check.Nil(err)
	res.Body.Close()
	check.Eq(res.StatusCode, http.StatusMovedPermanently)
	check.Eq(res.Header.Get("Location"), "/docs/")
}

func TestSiteServesGeneratedShell(t *testing.T) {
	defer recoverCheck(t)
	srv, appDir := newGeneratedSite(t, Shell{Title: "Generated App", Mount: "#root"})
	for _, path := range []string{"/", "/index.html"} {
		res := get(t, srv.URL+path)
		check.Eq(res.status, http.StatusOK, path)
		check.Eq(res.contentType, "text/html; charset=utf-8", path)
		mustContain(t, res.body, "<title>Generated App</title>")
		mustContain(t, res.body, `<div id="root" class="gust-root" data-gust-root>`)
		mustContain(t, res.body, `href="style.css"`)
		mustContain(t, res.body, `href="favicon.svg"`)
		mustContain(t, res.body, reloadTag)
	}

	res := get(t, srv.URL+"/boot.js")
	check.Eq(res.status, http.StatusOK)
	check.Eq(res.contentType, jsContentType)
	check.Eq(res.body, string(defaultBoot()))

	// Serving the generated shell never writes it into the app directory.
	for _, name := range []string{"index.html", "boot.js"} {
		if _, err := os.Stat(filepath.Join(appDir, name)); !os.IsNotExist(err) {
			t.Errorf("%s was written into the app directory", name)
		}
	}
}

func TestSiteDoesNotGenerateNestedIndexes(t *testing.T) {
	defer recoverCheck(t)
	srv, _ := newGeneratedSite(t, Shell{})
	for _, path := range []string{"/sub/", "/sub/index.html"} {
		res := get(t, srv.URL+path)
		check.Eq(res.status, http.StatusNotFound, path)
	}
}

func TestAssetName(t *testing.T) {
	defer recoverCheck(t)
	for in, want := range map[string]string{
		"/":              "index.html",
		"/style.css":     "style.css",
		"/a/b/c.png":     "a/b/c.png",
		"/a//b/../c.png": "a/c.png",
		"/d e/f.txt":     "d e/f.txt",
	} {
		name, ok := assetName(in)
		check.Eq(ok, true, in)
		check.Eq(name, want, in)
	}
	for _, in := range []string{"/.git/config", "/a/.b/c", "/main.go", "/a/main.go", "/dist/x.js", "/a/dist/x.js", "/x~", "/x.swp", "/x.tmp", "/a\\..\\b"} {
		_, ok := assetName(in)
		check.Eq(ok, false, in)
	}
}
