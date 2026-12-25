package devtools

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// batch is a set of file changes handled together.
type batch struct {
	// Rebuild is true when a Go source changed and the app must be rebuilt.
	Rebuild bool
	// Paths are the changed files, relative to the module directory, sorted.
	Paths []string
}

type fileState struct {
	modTime time.Time
	size    int64
}

// watcher detects changed files by polling. Go sources are watched across
// the whole module, so editing the framework rebuilds the app; everything
// else is watched in the app directory.
type watcher struct {
	moduleRoot, appDir string
	interval, settle   time.Duration

	last    map[string]fileState // state at the previous scan
	scanned time.Time            // time of the previous scan
	pending map[string]struct{}  // paths changed since the last batch
	since   time.Time            // when the oldest pending change was seen
}

// newWatcher records the current state of the watched files.
func newWatcher(a *app, interval, settle time.Duration) *watcher {
	w := &watcher{
		moduleRoot: a.moduleRoot,
		appDir:     a.dir,
		interval:   interval,
		settle:     settle,
		pending:    map[string]struct{}{},
	}
	w.scan(time.Now())
	return w
}

// poll scans the watched directories, at most once per interval, and returns
// the pending changes once they have stopped arriving for the settle time.
// Changes that land while a build runs are picked up by the next poll.
func (w *watcher) poll() (batch, bool) {
	now := time.Now()
	if now.Sub(w.scanned) >= w.interval {
		w.scan(now)
	}
	if len(w.pending) == 0 || now.Sub(w.since) < w.settle {
		return batch{}, false
	}
	b := batch{}
	for path := range w.pending {
		b.Rebuild = b.Rebuild || strings.HasSuffix(path, ".go")
		rel, err := filepath.Rel(w.moduleRoot, path)
		if err != nil {
			rel = path
		}
		b.Paths = append(b.Paths, rel)
	}
	slices.Sort(b.Paths)
	clear(w.pending)
	return b, true
}

// scan records the current state of the watched files and adds everything
// that differs from the previous scan to the pending changes. The first scan
// only establishes the starting state.
func (w *watcher) scan(now time.Time) {
	cur := map[string]fileState{}
	filepath.WalkDir(w.moduleRoot, func(path string, d fs.DirEntry, err error) error {
		return w.visit(cur, path, d, err, true)
	})
	filepath.WalkDir(w.appDir, func(path string, d fs.DirEntry, err error) error {
		return w.visit(cur, path, d, err, false)
	})
	if w.last != nil {
		settling := len(w.pending) > 0
		for path, state := range cur {
			if prev, ok := w.last[path]; !ok || prev != state {
				w.pending[path] = struct{}{}
			}
		}
		for path := range w.last {
			if _, ok := cur[path]; !ok {
				w.pending[path] = struct{}{}
			}
		}
		if !settling && len(w.pending) > 0 {
			w.since = now
		}
	}
	w.last, w.scanned = cur, now
}

// visit adds path to snap when it is watched. Unreadable directories are
// skipped rather than failing the scan.
func (w *watcher) visit(snap map[string]fileState, path string, d fs.DirEntry, err error, goSources bool) error {
	if err != nil {
		if d != nil && d.IsDir() {
			return fs.SkipDir
		}
		return nil
	}
	if d.IsDir() {
		if path != w.moduleRoot && path != w.appDir && skipDir(d.Name(), goSources) {
			return fs.SkipDir
		}
		return nil
	}
	goFile := strings.HasSuffix(d.Name(), ".go")
	if goFile != goSources || (!goSources && !isAsset(d.Name())) {
		return nil
	}
	info, err := d.Info()
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	snap[path] = fileState{modTime: info.ModTime(), size: info.Size()}
	return nil
}
