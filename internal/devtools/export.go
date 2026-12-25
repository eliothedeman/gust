package devtools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Build compiles the app and writes a self-contained static site to Out:
// index.html, main.wasm, wasm_exec.js and every other asset of the app. A
// generated index.html or boot.js fills in for one the app does not have.
func Build(ctx context.Context, o Options) error {
	a, err := o.prepare(ctx)
	if err != nil {
		return err
	}
	log := newLogger(o)
	out, err := a.outDir(o.Out)
	if err != nil {
		return err
	}

	log.info.Printf("building %s", log.path(a.dir))
	start := time.Now()
	if err := buildWasm(ctx, a.goBin, a.dir, filepath.Join(out, "main.wasm")); err != nil {
		// The compiler's output is logged once, with context.
		log.err.Printf("build failed in %s:\n%s", time.Since(start).Round(time.Millisecond), err)
		return errors.New("build failed")
	}
	if err := copyFile(a.wasmExec, filepath.Join(out, "wasm_exec.js")); err != nil {
		return fmt.Errorf("wasm_exec.js: %w", err)
	}
	n, err := export(a.dir, out)
	if err != nil {
		return err
	}
	generated, err := writeShell(a.dir, out, Shell{Title: o.Title, Mount: o.Mount})
	if err != nil {
		return err
	}
	log.info.Printf("wrote %d files to %s in %s", n+2+generated, log.path(out), time.Since(start).Round(time.Millisecond))
	return nil
}

// writeShell writes the generated page shell into out for the files appDir
// does not provide. The files are build artifacts, so they replace whatever
// an earlier build left there. It returns the number of files written.
func writeShell(appDir, out string, shell Shell) (int, error) {
	n := 0
	if !fileExists(filepath.Join(appDir, "index.html")) {
		if err := writeFile(filepath.Join(out, "index.html"), shell.indexHTML(appDir)); err != nil {
			return n, err
		}
		n++
	}
	if !fileExists(filepath.Join(appDir, "boot.js")) {
		if err := writeFile(filepath.Join(out, "boot.js"), defaultBoot()); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// export copies the web assets of appDir into out, which must already exist
// and differ from appDir. It returns the number of files written.
func export(appDir, out string) (int, error) {
	// Files already in the output are not assets. That only applies to an
	// output inside the app: an output around it holds the app itself.
	inOut := func(string) bool { return false }
	if rel, err := filepath.Rel(appDir, out); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		inOut = func(path string) bool {
			return path == out || strings.HasPrefix(path, out+string(filepath.Separator))
		}
	}
	n := 0
	err := filepath.WalkDir(appDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != appDir && (skipDir(d.Name(), false) || inOut(path)) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !isAsset(d.Name()) {
			return nil
		}
		rel, err := filepath.Rel(appDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(out, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := copyFile(path, target); err != nil {
			return err
		}
		n++
		return nil
	})
	return n, err
}

// isJunk reports whether name is an editor's scratch file.
func isJunk(name string) bool {
	return strings.HasSuffix(name, "~") || strings.HasSuffix(name, ".swp") || strings.HasSuffix(name, ".tmp")
}

// isAsset reports whether a file named name in the app directory is part of
// the site. Go sources, hidden files and editor scratch files are not.
func isAsset(name string) bool {
	return !strings.HasPrefix(name, ".") && !strings.HasSuffix(name, ".go") && !isJunk(name)
}

// skipDir reports whether a directory named name is never walked into. The
// output directory and hidden directories are skipped everywhere; when
// looking for Go sources, node_modules is skipped too.
func skipDir(name string, goSources bool) bool {
	return strings.HasPrefix(name, ".") || name == defaultOutDir || (goSources && name == "node_modules")
}
