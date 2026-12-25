package devtools

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Run serves the app and keeps it up to date. It builds the app, starts the
// server on Addr and then watches the app directory and the module around
// it: a change to a Go source rebuilds the app, and pages reload whenever a
// rebuild succeeds or another served file changes. A failed build leaves the
// previous binary in place and reports the compiler's output to the pages
// and the log. Run returns when ctx is done or the server fails.
func Run(ctx context.Context, o Options) error {
	a, err := o.prepare(ctx)
	if err != nil {
		return err
	}

	ln := o.listener
	if ln == nil {
		addr := o.Addr
		if addr == "" {
			addr = defaultAddr
		}
		ln, err = net.Listen("tcp", addr)
		if err != nil {
			return fmt.Errorf("listen on %s: %w (is something else already using it? choose another with -addr)", addr, err)
		}
	}
	defer ln.Close()

	log := newLogger(o)
	artifacts := filepath.Join(a.dir, artifactsDir)
	if err := os.MkdirAll(artifacts, 0o755); err != nil {
		return fmt.Errorf("build artifacts: %w", err)
	}
	if err := copyFile(a.wasmExec, filepath.Join(artifacts, wasmExecName)); err != nil {
		return fmt.Errorf("wasm_exec.js: %w", err)
	}

	hub := newHub(o.beat())
	d := &dev{app: a, hub: hub, log: log, wasm: filepath.Join(artifacts, wasmName)}
	w := newWatcher(a, o.poll(), o.settle())
	if !d.rebuild(ctx) {
		// The server starts anyway: the browser shows the error, and the
		// edit that fixes it takes effect without a restart.
		log.err.Print("the app is not built; the error is shown in the browser until a build succeeds")
	}

	srv := &http.Server{
		Handler:           newSiteHandler(a.dir, artifacts, hub, Shell{Title: o.Title, Mount: o.Mount}),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// No WriteTimeout: it would cut off the event stream.
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	log.info.Printf("serving %s", devURL(ln.Addr()))
	if a.moduleRoot == a.dir {
		log.info.Printf("watching %s", log.path(a.dir))
	} else {
		log.info.Printf("watching %s for Go sources and %s for everything else", log.path(a.moduleRoot), log.path(a.dir))
	}

	for {
		if b, ok := w.poll(); ok {
			if b.Rebuild {
				// A failed build leaves the pages on the last good one.
				if d.rebuild(ctx) {
					log.info.Printf("reloading pages: %s", strings.Join(b.Paths, ", "))
				}
			} else {
				hub.assetsChanged()
				log.info.Printf("reloading pages: %s", strings.Join(b.Paths, ", "))
			}
			continue
		}
		select {
		case err := <-serveErr:
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		case <-ctx.Done():
			// Close rather than Shutdown: browsers keep idle connections
			// open, and waiting for them to drain would only time out.
			return srv.Close()
		case <-time.After(o.poll()):
		}
	}
}

// dev is a running dev server.
type dev struct {
	app  *app
	hub  *hub
	log  *logger
	wasm string
}

// rebuild builds the app and reports the outcome to the pages. It reports
// whether the build succeeded.
func (d *dev) rebuild(ctx context.Context) bool {
	d.hub.buildStarted()
	d.log.info.Printf("building %s", d.log.path(d.app.dir))
	start := time.Now()
	err := buildWasm(ctx, d.app.goBin, d.app.dir, d.wasm)
	switch {
	case ctx.Err() != nil: // shutting down
	case err != nil:
		d.hub.buildFailed(err.Error())
		d.log.err.Printf("build failed in %s:\n%s", time.Since(start).Round(time.Millisecond), err)
	default:
		d.hub.buildSucceeded()
		d.log.info.Printf("build finished in %s", time.Since(start).Round(time.Millisecond))
		return true
	}
	return false
}

// devURL returns the URL users should open for a listener on addr.
func devURL(addr net.Addr) string {
	host, port, err := net.SplitHostPort(addr.String())
	if err != nil {
		return "http://" + addr.String()
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port)
}
