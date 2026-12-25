package devtools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eliothedeman/check"
)

func TestShellDefaults(t *testing.T) {
	defer recoverCheck(t)
	appDir := filepath.Join(t.TempDir(), "my-app")
	check.Nil(os.MkdirAll(appDir, 0o755))

	page := string(Shell{}.indexHTML(appDir))
	mustContain(t, page, "<title>my-app</title>")
	mustContain(t, page, `<div id="app" class="gust-root" data-gust-root>`)
	if strings.Contains(page, `href="style.css"`) {
		t.Error("the generated page links a stylesheet the app does not have")
	}
	if strings.Contains(page, `href="favicon.svg"`) {
		t.Error("the generated page links a favicon the app does not have")
	}
}

func TestShellOptions(t *testing.T) {
	defer recoverCheck(t)
	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"style.css":   "body{}",
		"favicon.svg": "<svg/>",
	})

	page := string(Shell{Title: "My <App>", Mount: "#root"}.indexHTML(appDir))
	mustContain(t, page, "<title>My &lt;App&gt;</title>")
	mustContain(t, page, `<div id="root" class="gust-root" data-gust-root>`)
	mustContain(t, page, `<link rel="stylesheet" href="style.css">`)
	mustContain(t, page, `<link rel="icon" href="favicon.svg" type="image/svg+xml">`)
}

func TestShellLinksOnlyExistingFiles(t *testing.T) {
	defer recoverCheck(t)
	for _, c := range []struct {
		name    string
		files   map[string]string
		style   bool
		favicon bool
	}{
		{"none", nil, false, false},
		{"stylesheet", map[string]string{"style.css": "body{}"}, true, false},
		{"favicon", map[string]string{"favicon.svg": "<svg/>"}, false, true},
		{"both", map[string]string{"style.css": "body{}", "favicon.svg": "<svg/>"}, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer recoverCheck(t)
			appDir := t.TempDir()
			writeFiles(t, appDir, c.files)
			page := string(Shell{}.indexHTML(appDir))
			check.Eq(strings.Contains(page, `href="style.css"`), c.style)
			check.Eq(strings.Contains(page, `href="favicon.svg"`), c.favicon)
		})
	}
}

func TestShellDoesNotLinkDirectories(t *testing.T) {
	defer recoverCheck(t)
	appDir := t.TempDir()
	for _, name := range []string{"style.css", "favicon.svg"} {
		check.Nil(os.MkdirAll(filepath.Join(appDir, name), 0o755))
	}
	page := string(Shell{}.indexHTML(appDir))
	if strings.Contains(page, `href="style.css"`) {
		t.Fatal("a directory named style.css was linked as a stylesheet")
	}
	if strings.Contains(page, `href="favicon.svg"`) {
		t.Fatal("a directory named favicon.svg was linked as a favicon")
	}
}

func TestShellEscapesMount(t *testing.T) {
	defer recoverCheck(t)
	mount := `#a"&<b>`
	page := string(Shell{Mount: mount}.indexHTML(t.TempDir()))
	if strings.Contains(page, mount) {
		t.Fatalf("the mount selector was not escaped: %q", mount)
	}
	for _, want := range []string{"&#34;", "&amp;", "&lt;", "&gt;"} {
		mustContain(t, page, want)
	}
}

func TestDefaultBoot(t *testing.T) {
	defer recoverCheck(t)
	boot := string(defaultBoot())
	for _, want := range []string{
		"main.wasm",
		"data-gust-root",
		"instantiateStreaming",
		"WebAssembly.instantiate",
		"errorScreen",
	} {
		mustContain(t, boot, want)
	}
}
