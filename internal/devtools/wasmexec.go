package devtools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// wasmExecEnv overrides where the wasm_exec.js shipped with the app comes from.
const wasmExecEnv = "GUST_WASM_EXEC"

// findWasmExec returns the wasm_exec.js matching the Go toolchain that builds
// the app. GUST_WASM_EXEC names a file to use instead.
func findWasmExec(ctx context.Context, goBin, appDir string) (string, error) {
	if p := os.Getenv(wasmExecEnv); p != "" {
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("%s: %w", wasmExecEnv, err)
		}
		return p, nil
	}
	root, err := goRoot(ctx, goBin, appDir)
	if err != nil {
		return "", err
	}
	return wasmExecInRoot(root)
}

// wasmExecInRoot returns the wasm_exec.js inside a GOROOT.
func wasmExecInRoot(goroot string) (string, error) {
	for _, rel := range []string{"lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"} {
		p := filepath.Join(goroot, filepath.FromSlash(rel))
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("wasm_exec.js not found in %s (looked in lib/wasm and misc/wasm); set %s to the wasm_exec.js matching your Go version", goroot, wasmExecEnv)
}
