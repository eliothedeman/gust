package devtools

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eliothedeman/check"
)

// watchFixture writes a module with an app directory inside it and returns a
// watcher over it with fast timings. The module root is <root>, the app is
// <root>/site.
func watchFixture(t *testing.T) (string, *watcher) {
	t.Helper()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"go.mod":                           "module example.com/site\n\ngo 1.24\n",
		"framework/framework.go":           "package framework",
		"node_modules/leftpad/pkg.go":      "package leftpad",
		"site/main.go":                     "package main",
		"site/index.html":                  "<html><body></body></html>",
		"site/style.css":                   "body{}",
		"site/assets/logo.svg":             "<svg/>",
		"site/.gust/main.wasm":             "old",
		"site/dist/old.js":                 "old",
		"site/.git/config":                 "old",
		"site/node_modules/leftpad.js":     "old",
		"site/node_modules/leftpad/pkg.go": "package leftpad",
		"site/notes.txt~":                  "old",
		"site/.style.css.swp":              "old",
		"site/scratch.tmp":                 "old",
	})
	return root, newWatcher(&app{dir: filepath.Join(root, "site"), moduleRoot: root}, time.Millisecond, 30*time.Millisecond)
}

// checkBatch asserts that got and want describe the same changes.
func checkBatch(t *testing.T, got, want batch) {
	t.Helper()
	defer recoverCheck(t)
	check.Eq(got.Rebuild, want.Rebuild, "needs rebuild")
	check.SliceEq(got.Paths, want.Paths)
}

// changed returns the single batch produced by the changes made since the
// previous call, waiting for the settle time to pass.
func changed(t *testing.T, w *watcher) batch {
	t.Helper()
	defer recoverCheck(t)
	deadline := time.Now().Add(2 * time.Second)
	for {
		b, ok := w.poll()
		if ok {
			time.Sleep(60 * time.Millisecond)
			if extra, again := w.poll(); again {
				t.Fatalf("changes split into batches %+v and %+v", b, extra)
			}
			return b
		}
		if time.Now().After(deadline) {
			t.Fatal("no change detected")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestWatcherClassifiesChanges(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(t *testing.T, root string)
		want   batch
	}{
		{"stylesheet", func(t *testing.T, root string) { write(t, root, "site/style.css", "body{color:red}") }, batch{Paths: []string{"site/style.css"}}},
		{"new asset", func(t *testing.T, root string) { write(t, root, "site/app.js", "") }, batch{Paths: []string{"site/app.js"}}},
		{"removed asset", func(t *testing.T, root string) { remove(t, root, "site/assets/logo.svg") }, batch{Paths: []string{"site/assets/logo.svg"}}},
		{"touched asset", func(t *testing.T, root string) { touch(t, root, "site/index.html") }, batch{Paths: []string{"site/index.html"}}},
		{"app source", func(t *testing.T, root string) { write(t, root, "site/main.go", "package main // edited") }, batch{Rebuild: true, Paths: []string{"site/main.go"}}},
		{"framework source outside the app", func(t *testing.T, root string) {
			write(t, root, "framework/framework.go", "package framework // edited")
		}, batch{Rebuild: true, Paths: []string{"framework/framework.go"}}},
		{"new source", func(t *testing.T, root string) { write(t, root, "framework/extra.go", "package framework") }, batch{Rebuild: true, Paths: []string{"framework/extra.go"}}},
		{"removed source", func(t *testing.T, root string) { remove(t, root, "framework/framework.go") }, batch{Rebuild: true, Paths: []string{"framework/framework.go"}}},
		{"touched source", func(t *testing.T, root string) { touch(t, root, "framework/framework.go") }, batch{Rebuild: true, Paths: []string{"framework/framework.go"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer recoverCheck(t)
			root, w := watchFixture(t)
			c.change(t, root)
			checkBatch(t, changed(t, w), c.want)
		})
	}
}

func TestWatcherIgnoresGeneratedFiles(t *testing.T) {
	defer recoverCheck(t)
	root, w := watchFixture(t)
	for _, name := range []string{
		"site/.gust/main.wasm",
		"site/.gust/main.wasm.123.tmp",
		"site/.gust/wasm_exec.js",
		"site/dist/app.js",
		"site/node_modules/leftpad/pkg.go",
		"node_modules/leftpad/pkg.go",
		"site/.git/config",
		"site/notes.txt~",
		"site/.style.css.swp",
		"site/scratch.tmp",
	} {
		write(t, root, name, "rewritten")
	}
	remove(t, root, "site/dist/old.js")
	remove(t, root, "site/.git/config")
	time.Sleep(50 * time.Millisecond)
	if b, ok := w.poll(); ok {
		t.Fatalf("unexpected batch %+v", b)
	}
}

func TestWatcherCoalescesChanges(t *testing.T) {
	defer recoverCheck(t)
	root, w := watchFixture(t)
	write(t, root, "site/style.css", "body{color:red}")
	time.Sleep(5 * time.Millisecond)
	write(t, root, "site/main.go", "package main // edited")

	checkBatch(t, changed(t, w), batch{Rebuild: true, Paths: []string{"site/main.go", "site/style.css"}})
}

func write(t *testing.T, root, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, root, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(name))); err != nil {
		t.Fatal(err)
	}
}

// touch changes a file's modification time without changing its content.
func touch(t *testing.T, root, name string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	when := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}
