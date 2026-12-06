package scale

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// checkRust is check-scale for Rust (PLAN §4.3): build with rustc the way take-truth does (the command line of a fixture with no
// dependency), run `-flows` with the source values of the meta, and compare the sinks that changed with the positive rows.
func checkRust(dir string, m Meta) error {
	out, err := exec.Command("rustc", "--version").Output()
	if err != nil {
		return fmt.Errorf("rustc --version: %v", err)
	}
	if v := strings.TrimPrefix(strings.TrimSpace(string(out)), "rustc "); v != m.Toolchain {
		return fmt.Errorf("%s: the toolchain is %q, the program was made for %q", dir, v, m.Toolchain)
	}
	tmp, err := os.MkdirTemp("", "scale-rust-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "bin")
	args := []string{"--edition=2024", "--crate-type=bin", "--crate-name=scalebench", "-C", "opt-level=0", "-C", "debuginfo=1",
		"-C", "debug-assertions=on", "-C", "overflow-checks=on", "-C", "panic=unwind", "--color=never", "-o", bin}
	if runtime.GOOS == "darwin" {
		args = append(args, "-C", "split-debuginfo=unpacked") // packed needs dsymutil, which the sandbox cannot run
	}
	cmd := exec.Command("rustc", append(args, "main.rs")...)
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: rustc: %v\n%s", dir, err, b)
	}
	if b, err := exec.Command(bin).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: run: %v\n%s", dir, err, b)
	}
	vals := make([]string, len(m.FlowSources))
	for i, v := range m.FlowSources {
		vals[i] = strconv.Itoa(v)
	}
	b, err := exec.Command(bin, "-flows", strings.Join(vals, ",")).Output()
	if err != nil {
		return fmt.Errorf("%s: run -flows: %v", dir, err)
	}
	ps, err := DecodePasses(b)
	if err != nil {
		return fmt.Errorf("%s: %v", dir, err)
	}
	return CheckPasses(dir, ps)
}
