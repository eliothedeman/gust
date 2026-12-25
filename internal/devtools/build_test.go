package devtools

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eliothedeman/check"
)

func TestBuildEnvTargetsWasm(t *testing.T) {
	defer recoverCheck(t)
	env := buildEnv([]string{"PATH=/bin", "GOOS=linux", "HOME=/h", "GOARCH=amd64", "GOOS=windows"})
	check.SliceEq(env, []string{"PATH=/bin", "HOME=/h", "GOOS=js", "GOARCH=wasm"})
}

func TestFindModuleRoot(t *testing.T) {
	defer recoverCheck(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "a", "b")
	check.Nil(os.MkdirAll(appDir, 0o755))
	writeFiles(t, root, map[string]string{"go.mod": "module example.com/site"})

	got, err := findModuleRoot(appDir)
	check.Nil(err)
	check.Eq(got, root)

	_, err = findModuleRoot(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "no go.mod") {
		t.Fatalf("got %v, want a missing module error", err)
	}
}

func TestWasmExecInRoot(t *testing.T) {
	defer recoverCheck(t)
	for _, c := range []struct{ name, layout string }{
		{"modern", "lib/wasm/wasm_exec.js"},
		{"legacy", "misc/wasm/wasm_exec.js"},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer recoverCheck(t)
			goroot := t.TempDir()
			writeFiles(t, goroot, map[string]string{c.layout: "class Go {}"})
			got, err := wasmExecInRoot(goroot)
			check.Nil(err)
			check.Eq(got, filepath.Join(goroot, filepath.FromSlash(c.layout)))
		})
	}

	_, err := wasmExecInRoot(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), wasmExecEnv) {
		t.Fatalf("got %v, want a hint to set %s", err, wasmExecEnv)
	}
}

func TestFindWasmExecOverride(t *testing.T) {
	defer recoverCheck(t)
	custom := filepath.Join(t.TempDir(), "custom_wasm_exec.js")
	writeFiles(t, filepath.Dir(custom), map[string]string{"custom_wasm_exec.js": "custom"})
	t.Setenv(wasmExecEnv, custom)

	got, err := findWasmExec(context.Background(), "go-that-must-not-run", t.TempDir())
	check.Nil(err)
	check.Eq(got, custom)

	t.Setenv(wasmExecEnv, filepath.Join(t.TempDir(), "missing.js"))
	if _, err := findWasmExec(context.Background(), "go", t.TempDir()); err == nil {
		t.Fatal("expected an error for a missing override")
	}
}

func TestFindWasmExecFromGoRoot(t *testing.T) {
	defer recoverCheck(t)
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go command not on PATH")
	}
	got, err := findWasmExec(t.Context(), goBin, t.TempDir())
	check.Nil(err)
	check.Eq(filepath.Base(got), wasmExecName)
	data, err := os.ReadFile(got)
	check.Nil(err)
	if !bytes.Contains(data, []byte("WebAssembly")) {
		t.Fatalf("%s does not look like wasm_exec.js", got)
	}
}

func TestWriteShellWritesMissingFiles(t *testing.T) {
	defer recoverCheck(t)
	appDir := t.TempDir()
	out := t.TempDir()
	writeFiles(t, appDir, map[string]string{"index.html": "app index"})

	n, err := writeShell(appDir, out, Shell{Title: "Generated"})
	check.Nil(err)
	check.Eq(n, 1)
	boot, err := os.ReadFile(filepath.Join(out, "boot.js"))
	check.Nil(err)
	check.SliceEq(boot, defaultBoot())
	if _, err := os.Stat(filepath.Join(out, "index.html")); !os.IsNotExist(err) {
		t.Fatal("the app's index.html was replaced by a generated one")
	}
}

func TestWriteShellKeepsAppFiles(t *testing.T) {
	defer recoverCheck(t)
	appDir := t.TempDir()
	out := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"index.html": "app index",
		"boot.js":    "app boot",
	})

	n, err := writeShell(appDir, out, Shell{Title: "Generated"})
	check.Nil(err)
	check.Eq(n, 0)
	entries, err := os.ReadDir(out)
	check.Nil(err)
	check.Eq(len(entries), 0)
}

func TestBuildWritesGeneratedShell(t *testing.T) {
	requireBuild(t)
	defer recoverCheck(t)
	site := copyFixture(t)
	appDir := filepath.Join(site, "web")
	for _, name := range []string{"index.html", "boot.js"} {
		check.Nil(os.Remove(filepath.Join(appDir, name)))
	}
	out := filepath.Join(appDir, "dist")
	writeFiles(t, out, map[string]string{
		"index.html": "stale",
		"boot.js":    "stale",
		"keep.txt":   "keep",
	})

	var logs bytes.Buffer
	err := Build(t.Context(), Options{
		Dir:    appDir,
		Title:  "Built <App>",
		Mount:  "#root",
		Stdout: &logs,
		Stderr: io.Discard,
	})
	check.Nil(err)

	index, err := os.ReadFile(filepath.Join(out, "index.html"))
	check.Nil(err)
	page := string(index)
	mustContain(t, page, "<title>Built &lt;App&gt;</title>")
	mustContain(t, page, `<div id="root" class="gust-root" data-gust-root>`)
	mustContain(t, page, `<link rel="stylesheet" href="style.css">`)
	if strings.Contains(page, "__gust/reload.js") {
		t.Fatal("the build output carries the dev server's reload client")
	}
	boot, err := os.ReadFile(filepath.Join(out, "boot.js"))
	check.Nil(err)
	check.SliceEq(boot, defaultBoot())

	// The generated shell is a build artifact, not app source.
	for _, name := range []string{"index.html", "boot.js"} {
		if _, err := os.Stat(filepath.Join(appDir, name)); !os.IsNotExist(err) {
			t.Errorf("%s was written into the app directory", name)
		}
	}
	// Unrelated files in the output directory are left alone.
	keep, err := os.ReadFile(filepath.Join(out, "keep.txt"))
	check.Nil(err)
	check.SliceEq(keep, []byte("keep"))
	// Two assets, main.wasm, wasm_exec.js and the two generated shell files.
	mustContain(t, logs.String(), "wrote 6 files to")
}

func TestBuildWasm(t *testing.T) {
	requireBuild(t)
	defer recoverCheck(t)
	goBin, err := exec.LookPath("go")
	check.Nil(err)
	site := copyFixture(t)
	appDir := filepath.Join(site, "web")
	dst := filepath.Join(t.TempDir(), "main.wasm")

	check.Nil(buildWasm(t.Context(), goBin, appDir, dst))
	data, err := os.ReadFile(dst)
	check.Nil(err)
	check.SliceEq(data[:4], []byte("\x00asm"))
	// The temporary file is gone: only the binary is left behind.
	entries, err := os.ReadDir(filepath.Dir(dst))
	check.Nil(err)
	check.Eq(len(entries), 1)

	// A broken build leaves the previous binary in place and reports the
	// compiler's output.
	main := filepath.Join(appDir, "main.go")
	source, err := os.ReadFile(main)
	check.Nil(err)
	writeFiles(t, appDir, map[string]string{"main.go": string(source) + "\nnot go\n"})
	err = buildWasm(t.Context(), goBin, appDir, dst)
	if err == nil || !strings.Contains(err.Error(), "syntax error") {
		t.Fatalf("got %v, want the compiler's syntax error", err)
	}
	if strings.TrimSpace(err.Error()) != err.Error() {
		t.Fatalf("compiler output is not trimmed: %q", err)
	}
	entries, err = os.ReadDir(filepath.Dir(dst))
	check.Nil(err)
	check.Eq(len(entries), 1)
	kept, err := os.ReadFile(dst)
	check.Nil(err)
	check.SliceEq(kept, data)
}
