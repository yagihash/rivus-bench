package scale

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// checkRust is check-scale for Rust: build with rustc the way take-truth does (the command line of a fixture with no
// dependency), run `-flows` with the source values of the meta, and compare the sinks that changed with the positive rows.
func checkRust(dir string, m Meta) error {
	tmp, err := os.MkdirTemp("", "scale-rust-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "bin")
	base := []string{"--edition=2024", "-C", "opt-level=0", "-C", "debuginfo=1", "-C", "debug-assertions=on", "-C", "overflow-checks=on",
		"-C", "panic=unwind", "--color=never"}
	if runtime.GOOS == "darwin" {
		base = append(base, "-C", "split-debuginfo=unpacked") // packed needs dsymutil, which the sandbox cannot run
	}
	args := append(slices.Clone(base), "--crate-type=bin", "--crate-name=scalebench", "-o", bin)
	if dep := rustDepCrate(m.Shape); dep != "" { // a crate of its own: build it as an rlib first, then link the application to it
		rlib := filepath.Join(tmp, "lib"+dep+".rlib")
		lib := exec.Command("rustc", append(slices.Clone(base), "--crate-type=rlib", "--crate-name="+dep, "-o", rlib, dep+"/src/lib.rs")...)
		lib.Dir = dir
		if b, err := lib.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: rustc %s: %v\n%s", dir, dep, err, b)
		}
		args = append(args, "--extern", dep+"="+rlib)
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
	b, err := runFlows(exec.Command(bin, "-flows", strings.Join(vals, ",")))
	if err != nil {
		return fmt.Errorf("%s: run -flows: %v", dir, err)
	}
	ps, err := DecodePasses(b)
	if err != nil {
		return fmt.Errorf("%s: %v", dir, err)
	}
	return CheckPasses(dir, ps)
}

// rustDepCrate is the path crate of a shape that has one, or "".
func rustDepCrate(shape string) string {
	switch shape {
	case "bigdep":
		return "biglib"
	case "wrapdep":
		return "wraplib"
	}
	return ""
}
