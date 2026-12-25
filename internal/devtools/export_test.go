package devtools

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/eliothedeman/check"
)

// tree lists the files under dir, relative to it and sorted.
func tree(t *testing.T, dir string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	check.Nil(err)
	sort.Strings(files)
	return files
}

func TestExportCopiesAssetsOnly(t *testing.T) {
	defer recoverCheck(t)
	appDir := t.TempDir()
	out := filepath.Join(t.TempDir(), "out")
	check.Nil(os.MkdirAll(filepath.Join(out, "stale"), 0o755))
	writeFiles(t, appDir, map[string]string{
		"index.html":            "<html><body>hi</body></html>",
		"boot.js":               "boot",
		"assets/logo.svg":       "<svg/>",
		"assets/deep/pixel.png": "png",
		"README.md":             "readme",
		"main.go":               "package main",
		"main_native.go":        "package main",
		".hidden/file":          "hidden",
		".gust/main.wasm":       "wasm",
		".git/config":           "git",
		"dist/old.html":         "old",
		"assets/.DS_Store":      "junk",
		"assets/editor.swp":     "junk",
		"notes.txt~":            "junk",
	})
	writeFiles(t, out, map[string]string{"stale/keep.txt": "stale"})

	// A site may be served by another user: files keep the permissions of
	// their source instead of those of the private temporary file.
	check.Nil(os.Chmod(filepath.Join(appDir, "assets", "logo.svg"), 0o604))

	n, err := export(appDir, out)
	check.Nil(err)
	check.Eq(n, 5)
	check.SliceEq(tree(t, out), []string{"README.md", "assets/deep/pixel.png", "assets/logo.svg", "boot.js", "index.html", "stale/keep.txt"})
	info, err := os.Stat(filepath.Join(out, "assets", "logo.svg"))
	check.Nil(err)
	check.Eq(info.Mode().Perm(), os.FileMode(0o604))
	data, err := os.ReadFile(filepath.Join(out, "assets", "logo.svg"))
	check.Nil(err)
	check.SliceEq(data, []byte("<svg/>"))
}

func TestExportSkipsOutputInsideApp(t *testing.T) {
	defer recoverCheck(t)
	appDir := t.TempDir()
	out := filepath.Join(appDir, "public", "site")
	writeFiles(t, appDir, map[string]string{
		"index.html":                "<html><body>hi</body></html>",
		"keep.txt":                  "asset",
		"public/site/generated.txt": "from an earlier build",
	})
	n, err := export(appDir, out)
	check.Nil(err)
	check.Eq(n, 2)
	check.SliceEq(tree(t, filepath.Join(appDir, "public")), []string{"site/generated.txt", "site/index.html", "site/keep.txt"})
}

func TestOutDirRejectsAppDir(t *testing.T) {
	defer recoverCheck(t)
	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{"index.html": "<html></html>"})

	_, err := (&app{dir: appDir}).outDir(appDir)
	check.ErrIs(err, ErrOutIsAppDir)
	_, err = (&app{dir: appDir}).outDir(filepath.Join(appDir, "sub", ".."))
	check.ErrIs(err, ErrOutIsAppDir)

	// A link to the app is still the app.
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(appDir, link); err != nil {
		t.Skipf("symbolic links unavailable: %v", err)
	}
	_, err = (&app{dir: appDir}).outDir(link)
	check.ErrIs(err, ErrOutIsAppDir)
}

func TestOutDirAllowsParentOfApp(t *testing.T) {
	defer recoverCheck(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "site")
	check.Nil(os.MkdirAll(appDir, 0o755))
	writeFiles(t, appDir, map[string]string{"index.html": "<html></html>", "assets/logo.svg": "<svg/>"})

	out, err := (&app{dir: appDir}).outDir(root)
	check.Nil(err)
	check.Eq(out, root)
	n, err := export(appDir, out)
	check.Nil(err)
	check.Eq(n, 2)
	check.SliceEq(tree(t, root), []string{"assets/logo.svg", "index.html", "site/assets/logo.svg", "site/index.html"})
}

func TestLoggerPath(t *testing.T) {
	defer recoverCheck(t)
	cwd, err := os.Getwd()
	check.Nil(err)
	log := newLogger(Options{})
	check.Eq(log.path(cwd), ".")
	check.Eq(log.path(filepath.Join(cwd, "examples", "website")), filepath.Join("examples", "website"))
	check.Eq(log.path(filepath.Dir(cwd)), filepath.Dir(cwd))
	check.Eq(log.path(filepath.Join(filepath.Dir(cwd), "elsewhere")), filepath.Join(filepath.Dir(cwd), "elsewhere"))
}

func TestBuildFailsOutsideModule(t *testing.T) {
	defer recoverCheck(t)
	err := Build(t.Context(), Options{Dir: t.TempDir(), Out: filepath.Join(t.TempDir(), "out")})
	if err == nil || !strings.Contains(err.Error(), "no go.mod") {
		t.Fatalf("got %v, want a missing module error", err)
	}
}
