package devtools

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// buildEnv returns the process environment set up to target js/wasm. Any
// GOOS and GOARCH already in it are dropped rather than overridden: which
// duplicate wins is platform specific.
func buildEnv(env []string) []string {
	out := make([]string, 0, len(env)+2)
	for _, kv := range env {
		if strings.HasPrefix(kv, "GOOS=") || strings.HasPrefix(kv, "GOARCH=") {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "GOOS=js", "GOARCH=wasm")
}

// runGo runs the go command in dir and returns its standard output.
func runGo(ctx context.Context, goBin, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, goBin, args...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// goRoot returns the GOROOT of the toolchain that builds the app. It is
// queried in the app directory so a go.mod toolchain requirement applies
// to the lookup exactly as it does to the build.
func goRoot(ctx context.Context, goBin, appDir string) (string, error) {
	root, err := runGo(ctx, goBin, appDir, "env", "GOROOT")
	if err != nil {
		return "", err
	}
	if root == "" {
		return "", errors.New("go env GOROOT returned an empty path")
	}
	return root, nil
}

// buildWasm compiles the main package in appDir into dst. dst appears
// atomically or not at all, so a browser never fetchs a half-written
// binary. The error message is the compiler's output.
func buildWasm(ctx context.Context, goBin, appDir, dst string) error {
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".main.wasm-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once the rename succeeded

	cmd := exec.CommandContext(ctx, goBin, "build", "-buildvcs=false", "-o", tmp.Name(), ".")
	cmd.Dir = appDir
	cmd.Env = buildEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return errors.New(msg)
		}
		return fmt.Errorf("go build: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

// writeFile writes data to dst through a temporary file in dst's directory,
// leaving dst either untouched or completely replaced.
func writeFile(dst string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once the rename succeeded

	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

// copyFile writes src to dst through a temporary file in dst's directory,
// leaving dst either untouched or completely replaced. dst gets the
// permission bits of src: temporary files are private by default, but the
// result may be read by a web server running as another user.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once the rename succeeded

	if _, err = io.Copy(tmp, in); err != nil {
		return err
	}
	if err = tmp.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}
