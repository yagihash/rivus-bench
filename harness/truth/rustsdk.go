package truth

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// On macOS the linker of the Command Line Tools can be older than the newest SDK next to it
// (ld 26.6 and MacOSX27.0.sdk, whose .tbd files list arm64e.x1-macos: "unknown architecture"), and the
// default developer dir resolves through /var/select/developer_dir, which the sandbox cannot read. So the
// Rust builds pin DEVELOPER_DIR and an SDK that links, unless the caller set DEVELOPER_DIR or SDKROOT.
// Linux is left alone. See docs/DESIGN.md §2.6.

const cltDir = "/Library/Developer/CommandLineTools"

// sdkCandidates lists the SDKs in sdksDir in the order to try: the MacOSX.sdk symlink, then the other
// MacOSX*.sdk from the newest to the oldest.
func sdkCandidates(sdksDir string) []string {
	ents, _ := os.ReadDir(sdksDir)
	var rest []string
	first := ""
	for _, e := range ents {
		n := e.Name()
		switch {
		case n == "MacOSX.sdk":
			first = n
		case strings.HasPrefix(n, "MacOSX") && strings.HasSuffix(n, ".sdk"):
			rest = append(rest, n)
		}
	}
	sort.Slice(rest, func(i, j int) bool { return sdkNewer(rest[i], rest[j]) })
	var out []string
	if first != "" {
		out = append(out, filepath.Join(sdksDir, first))
	}
	for _, n := range rest {
		out = append(out, filepath.Join(sdksDir, n))
	}
	return out
}

// sdkNewer compares the version in "MacOSX27.0.sdk" numerically, then by name.
func sdkNewer(a, b string) bool {
	va, vb := sdkVersion(a), sdkVersion(b)
	for i := 0; i < len(va) || i < len(vb); i++ {
		x, y := 0, 0
		if i < len(va) {
			x = va[i]
		}
		if i < len(vb) {
			y = vb[i]
		}
		if x != y {
			return x > y
		}
	}
	return a > b
}

func sdkVersion(name string) []int {
	var v []int
	for _, p := range strings.Split(strings.TrimSuffix(strings.TrimPrefix(name, "MacOSX"), ".sdk"), ".") {
		n, _ := strconv.Atoi(p)
		v = append(v, n)
	}
	return v
}

// pickSDK returns the first candidate in sdksDir that link accepts.
func pickSDK(sdksDir string, link func(sdk string) error) (string, error) {
	var tried []string
	for _, sdk := range sdkCandidates(sdksDir) {
		err := link(sdk)
		if err == nil {
			return sdk, nil
		}
		tried = append(tried, fmt.Sprintf("%s: %v", filepath.Base(sdk), firstLine(err.Error())))
	}
	return "", fmt.Errorf("no SDK in %s links a Rust program (%s)", sdksDir, strings.Join(tried, "; "))
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// rustLinkEnv returns the variables that the Rust builds need on top of the environment: none unless
// on macOS with the Command Line Tools present and neither DEVELOPER_DIR nor SDKROOT set. dir is where
// rustc runs (the repository: rust-toolchain.toml). The choice is made once per process.
func rustLinkEnv(dir string) ([]string, error) {
	linkEnvOnce.Do(func() {
		linkEnv, linkEnvErr = chooseLinkEnv(runtime.GOOS, os.Getenv, cltDir, func(env []string) error { return rustcLink(dir, env) })
	})
	return linkEnv, linkEnvErr
}

var (
	linkEnvOnce sync.Once
	linkEnv     []string
	linkEnvErr  error
)

func chooseLinkEnv(goos string, getenv func(string) string, clt string, link func(env []string) error) ([]string, error) {
	if goos != "darwin" || getenv("DEVELOPER_DIR") != "" || getenv("SDKROOT") != "" {
		return nil, nil
	}
	if st, err := os.Stat(clt); err != nil || !st.IsDir() {
		return nil, nil
	}
	sdk, err := pickSDK(filepath.Join(clt, "SDKs"), func(sdk string) error {
		return link([]string{"DEVELOPER_DIR=" + clt, "SDKROOT=" + sdk})
	})
	if err != nil {
		return nil, fmt.Errorf("%w\nTwo causes: the default developer dir resolves through /var/select/developer_dir, which the sandbox cannot read; "+
			"and the Command Line Tools' ld can be older than the newest SDK, whose .tbd files list architectures it rejects (arm64e.x1-macos). "+
			"Set DEVELOPER_DIR and SDKROOT yourself to a pair that links", err)
	}
	return []string{"DEVELOPER_DIR=" + clt, "SDKROOT=" + sdk}, nil
}

// rustcLink links a tiny program with rustc under env.
func rustcLink(dir string, env []string) error {
	tmp, err := os.MkdirTemp("", "rustlink")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	src := filepath.Join(tmp, "main.rs")
	if err := os.WriteFile(src, []byte("fn main() {}\n"), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("rustc", src, "-o", filepath.Join(tmp, "main"))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, b)
	}
	return nil
}
