package devtools

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// recoverCheck reports a failed check assertion as a test failure. check
// panics on failure; recovering it keeps the rest of the package's tests
// running and reports the failure against the test that caused it.
func recoverCheck(t *testing.T) {
	if r := recover(); r != nil {
		t.Fatalf("check failed: %v", r)
	}
}

// requireBuild skips tests that compile wasm when -short is set.
func requireBuild(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("compiles wasm; skipped with -short")
	}
}

// copyFixture copies the test app in testdata/site to a fresh temporary
// module and returns its root.
func copyFixture(t *testing.T) string {
	t.Helper()
	const src = "testdata/site"
	dst := filepath.Join(t.TempDir(), "site")
	if err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == artifactsDir {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, strings.TrimPrefix(path, src))
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	}); err != nil {
		t.Fatalf("copying %s: %v", src, err)
	}
	return dst
}

// waitFor polls cond until it holds, failing the test at the deadline.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
