package devtools

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/eliothedeman/check"
)

// devSession is a dev server running on a copy of the test app.
type devSession struct {
	site   string // module directory of the app
	appDir string
	url    string
	logs   bytes.Buffer // standard output of the server
	errs   bytes.Buffer // standard error of the server

	cancel  context.CancelFunc
	done    chan error
	stopped bool
}

// startDev runs the app in site's web directory on a free local port.
func startDev(t *testing.T, site string) *devSession {
	t.Helper()
	return startDevWith(t, site, Shell{})
}

// startDevWith runs the app with the given generated-shell configuration. The
// watcher is sped up so changes are picked up quickly.
func startDevWith(t *testing.T, site string, shell Shell) *devSession {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	check.Nil(err)
	ctx, cancel := context.WithCancel(context.Background())
	s := &devSession{
		site:   site,
		appDir: filepath.Join(site, "web"),
		url:    "http://" + ln.Addr().String(),
		cancel: cancel,
		done:   make(chan error, 1),
	}
	go func() {
		s.done <- Run(ctx, Options{
			Dir:          s.appDir,
			Title:        shell.Title,
			Mount:        shell.Mount,
			listener:     ln,
			pollInterval: 10 * time.Millisecond,
			debounce:     30 * time.Millisecond,
			Stdout:       &s.logs,
			Stderr:       &s.errs,
		})
	}()
	t.Cleanup(func() {
		if !s.stopped {
			s.cancel()
			<-s.done
		}
	})
	return s
}

// stop interrupts the server and waits for it to exit. The logs are safe to
// read once it returns.
func (s *devSession) stop(t *testing.T) error {
	t.Helper()
	defer recoverCheck(t)
	s.stopped = true
	s.cancel()
	select {
	case err := <-s.done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("dev server did not stop")
		return nil
	}
}

// waitStatus requests path until the server answers with want. Requests
// queue up while the first build is still running.
func (s *devSession) waitStatus(t *testing.T, path string, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		res, err := http.Get(s.url + path)
		if err == nil {
			res.Body.Close()
			if res.StatusCode == want {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("gave up waiting for %d from %s", want, path)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func statusOf(t *testing.T, url string) int {
	t.Helper()
	res, err := http.Get(url)
	check.Nil(err)
	res.Body.Close()
	return res.StatusCode
}

func TestDevReloadsOnChange(t *testing.T) {
	requireBuild(t)
	defer recoverCheck(t)
	site := copyFixture(t)
	s := startDev(t, site)
	s.waitStatus(t, "/"+wasmName, http.StatusOK)
	s.waitStatus(t, "/", http.StatusOK)
	body, br := openEvents(t, s.url)

	// An asset change reloads pages without building.
	write(t, site, "web/style.css", "body{color:red}")
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})

	// A Go source anywhere in the module rebuilds the app.
	write(t, site, "lib/lib.go", "package lib\n\nconst Title = \"edited\"\n")
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindBuilding})
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})

	// A failed rebuild reports the compiler's output and keeps the last
	// good binary.
	main := filepath.Join(site, "web", "main.go")
	source, err := os.ReadFile(main)
	check.Nil(err)
	write(t, site, "web/main.go", string(source)+"\nnot go\n")
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindBuilding})
	failed := nextEvent(t, body, br)
	check.Eq(failed.Kind, eventKindError)
	if !strings.Contains(failed.Message, "syntax error") {
		t.Fatalf("error event lacks the compiler's output: %q", failed.Message)
	}
	check.Eq(statusOf(t, s.url+"/"+wasmName), http.StatusOK)

	// A page opened while the build is broken starts with the error.
	late, lateBr := openEvents(t, s.url)
	check.Eq(nextEvent(t, late, lateBr), failed)
	late.Close()

	// Fixing the source rebuilds, after which pages start clean again.
	write(t, site, "web/main.go", string(source))
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindBuilding})
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})
	fresh, freshBr := openEvents(t, s.url)
	write(t, site, "web/style.css", "body{color:blue}")
	check.Eq(nextEvent(t, fresh, freshBr), event{Kind: eventKindReload})

	check.Nil(s.stop(t))
	mustContain(t, s.logs.String(), "build finished")
	mustContain(t, s.logs.String(), "serving "+s.url)
	// Both kinds of change name the files they reacted to.
	mustContain(t, s.logs.String(), "reloading pages: web/style.css")
	mustContain(t, s.logs.String(), "reloading pages: lib/lib.go")
	if strings.Contains(s.errs.String(), "the app is not built") {
		t.Fatalf("the server logged a startup failure:\n%s", s.errs.String())
	}
}

func TestDevServesAppThatFailsToBuild(t *testing.T) {
	requireBuild(t)
	defer recoverCheck(t)
	site := copyFixture(t)
	main := filepath.Join(site, "web", "main.go")
	source, err := os.ReadFile(main)
	check.Nil(err)
	write(t, site, "web/main.go", string(source)+"\nnot go\n")
	s := startDev(t, site)

	body, br := openEvents(t, s.url)
	failed := nextEvent(t, body, br)
	check.Eq(failed.Kind, eventKindError)
	if !strings.Contains(failed.Message, "syntax error") {
		t.Fatalf("error event lacks the compiler's output: %q", failed.Message)
	}

	// The page and the reload client are served; only the binary is missing.
	page := get(t, s.url+"/")
	check.Eq(page.status, http.StatusOK)
	check.Eq(page.contentType, "text/html; charset=utf-8")
	mustContain(t, page.body, reloadTag)
	check.Eq(statusOf(t, s.url+"/__gust/reload.js"), http.StatusOK)
	check.Eq(statusOf(t, s.url+"/"+wasmName), http.StatusNotFound)

	// The edit that fixes the app takes effect without a restart.
	write(t, site, "web/main.go", string(source))
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindBuilding})
	check.Eq(nextEvent(t, body, br), event{Kind: eventKindReload})
	s.waitStatus(t, "/"+wasmName, http.StatusOK)

	check.Nil(s.stop(t))
	mustContain(t, s.errs.String(), "build failed")
	mustContain(t, s.errs.String(), "syntax error")
}

func TestDevServesGeneratedShell(t *testing.T) {
	requireBuild(t)
	defer recoverCheck(t)
	site := copyFixture(t)
	for _, name := range []string{"index.html", "boot.js"} {
		check.Nil(os.Remove(filepath.Join(site, "web", name)))
	}
	s := startDevWith(t, site, Shell{Title: "Dev Shell", Mount: "#root"})
	s.waitStatus(t, "/", http.StatusOK)

	page := get(t, s.url+"/")
	check.Eq(page.status, http.StatusOK)
	check.Eq(page.contentType, "text/html; charset=utf-8")
	mustContain(t, page.body, "<title>Dev Shell</title>")
	mustContain(t, page.body, `<div id="root" class="gust-root" data-gust-root>`)
	mustContain(t, page.body, reloadTag)

	boot := get(t, s.url+"/boot.js")
	check.Eq(boot.status, http.StatusOK)
	check.Eq(boot.contentType, jsContentType)
	check.Eq(boot.body, string(defaultBoot()))

	// The dev server never writes the generated shell into the app directory.
	for _, name := range []string{"index.html", "boot.js"} {
		if _, err := os.Stat(filepath.Join(s.appDir, name)); !os.IsNotExist(err) {
			t.Errorf("%s was written into the app directory", name)
		}
	}

	check.Nil(s.stop(t))
}

func TestRunFailsWhenPortIsTaken(t *testing.T) {
	defer recoverCheck(t)
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	check.Nil(err)
	defer taken.Close()

	err = Run(t.Context(), Options{Dir: filepath.Join(copyFixture(t), "web"), Addr: taken.Addr().String()})
	if err == nil || !strings.Contains(err.Error(), "listen on "+taken.Addr().String()) || !strings.Contains(err.Error(), "-addr") {
		t.Fatalf("got %v, want an error naming the address and -addr", err)
	}
}
