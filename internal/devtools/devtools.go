// Package devtools implements the gust dev and gust build commands: a wasm
// build pipeline, a static site export, and a dev server that rebuilds the
// app and reloads open pages when files change.
package devtools

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// artifactsDir holds main.wasm and wasm_exec.js for gust dev.
	artifactsDir = ".gust"
	// defaultOutDir is where gust build writes the site, relative to the app.
	defaultOutDir = "dist"
	defaultAddr   = ":8080"

	defaultPoll      = 250 * time.Millisecond
	defaultDebounce  = 200 * time.Millisecond
	defaultHeartbeat = 15 * time.Second
)

// ErrOutIsAppDir is returned when gust build is asked to write the site over
// the app it is built from.
var ErrOutIsAppDir = errors.New("output directory must not be the app directory")

// Options configures Run and Build. The zero value serves the working
// directory on :8080.
type Options struct {
	// Dir is the app directory: a Go main package and its assets. index.html
	// and boot.js may override the generated page shell. Empty means the
	// working directory.
	Dir string
	// Addr is the address the dev server listens on. Empty means ":8080".
	Addr string
	// Out is the directory gust build writes to. Empty means "<Dir>/dist".
	Out string
	// Title is the title of the generated page shell. Empty means the base
	// name of Dir. An index.html in the app directory takes precedence.
	Title string
	// Mount is the id selector of the element the app mounts into. Empty means
	// "#app". It only affects the generated page shell.
	Mount string
	// Stdout and Stderr receive logs. Nil means os.Stdout and os.Stderr.
	Stdout, Stderr io.Writer

	// listener is used instead of Addr when set.
	listener net.Listener
	// Timings, overridable so tests can run quickly.
	pollInterval, debounce, heartbeat time.Duration
}

func (o Options) poll() time.Duration {
	if o.pollInterval > 0 {
		return o.pollInterval
	}
	return defaultPoll
}

func (o Options) settle() time.Duration {
	if o.debounce > 0 {
		return o.debounce
	}
	return defaultDebounce
}

func (o Options) beat() time.Duration {
	if o.heartbeat > 0 {
		return o.heartbeat
	}
	return defaultHeartbeat
}

// app is an app resolved for building.
type app struct {
	dir        string // absolute path of the app directory
	moduleRoot string // absolute path of the module directory containing it
	goBin      string // go command that builds it
	wasmExec   string // wasm_exec.js matching that go command
}

// prepare resolves Dir into an app, looking up the module it belongs to and
// the tools needed to build it.
func (o Options) prepare(ctx context.Context) (*app, error) {
	dir := o.Dir
	if dir == "" {
		dir = "."
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if st, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("app directory: %w", err)
	} else if !st.IsDir() {
		return nil, fmt.Errorf("app directory %s is not a directory", dir)
	}
	root, err := findModuleRoot(dir)
	if err != nil {
		return nil, err
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		return nil, fmt.Errorf("gust builds with the go command: %w", err)
	}
	wasmExec, err := findWasmExec(ctx, goBin, dir)
	if err != nil {
		return nil, err
	}
	return &app{dir: dir, moduleRoot: root, goBin: goBin, wasmExec: wasmExec}, nil
}

// outDir resolves the gust build output directory and rejects the app itself.
func (a *app) outDir(out string) (string, error) {
	if out == "" {
		out = filepath.Join(a.dir, defaultOutDir)
	}
	out, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", fmt.Errorf("output directory: %w", err)
	}
	// Compare through symbolic links: -out may be a link to the app.
	realOut, err := filepath.EvalSymlinks(out)
	if err != nil {
		return "", err
	}
	realApp, err := filepath.EvalSymlinks(a.dir)
	if err != nil {
		return "", err
	}
	if realOut == realApp {
		return "", fmt.Errorf("%s: %w", out, ErrOutIsAppDir)
	}
	return out, nil
}

type logger struct {
	info *log.Logger
	err  *log.Logger
	cwd  string
}

func newLogger(o Options) *logger {
	stdout, stderr := o.Stdout, o.Stderr
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	cwd, _ := os.Getwd()
	return &logger{
		info: log.New(stdout, "gust: ", 0),
		err:  log.New(stderr, "gust: error: ", 0),
		cwd:  cwd,
	}
}

// path shows an absolute path the way the user named it: relative to the
// working directory when it is inside it.
func (l *logger) path(dir string) string {
	if rel, err := filepath.Rel(l.cwd, dir); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return rel
	}
	return dir
}

// findModuleRoot returns the nearest directory at or above dir that holds a
// go.mod.
func findModuleRoot(dir string) (string, error) {
	start := dir
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found in %s or any of its parents; a gust app must live inside a Go module", start)
		}
		dir = parent
	}
}
