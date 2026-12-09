package truth

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// The Rust take of the xmod set (G17): combos/rust/xmod/fixtures/<id>/ is a cargo workspace of the crates app (fixture.rs, the driver) and
// lib (src/lib.rs, the callee); see harness/combos/rustxmod.go for the layout. It is built by `cargo build --offline --manifest-path
// <id>/Cargo.toml`, in the layout of a fixture of fixtures/rust (the manifests name the runtime from there), with a target directory per
// fixture, as the base set is. Cargo gives the frames paths below the workspace root, so a call from the app is in app/fixture.rs and one
// from the lib in lib/src/lib.rs: the paths of the rows. The runtime knows the fixture's file by its last segment (`fixture.rs`) and the lib
// as an extra file; xmodRustFlowCalls gives the first its path below <id>.
//
// This is in its own file, not in rust.go: a file of rustTakeGo moves the shared input hash of truth/rust, and the xmod set is not part of it.

const rustXmodMain = "app/fixture.rs"

func rustXmodLang(l *Lang) {
	l.File = rustXmodMain
	l.Extras = rustXmodExtras
	l.BuildExtra = rustXmodBuild
	flowCalls := l.FlowCalls
	l.FlowCalls = func(art string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		obs, strs, log, err := flowCalls(art, sources)
		for _, cs := range log {
			for i := range cs {
				if cs[i].File == "fixture.rs" {
					cs[i].File = rustXmodMain
				}
			}
		}
		return obs, strs, log, err
	}
}

// rustXmodExtras lists the .rs files of the workspace besides app/fixture.rs and the driver app/main.rs.
func rustXmodExtras(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if rel, e := filepath.Rel(dir, p); err == nil && e == nil && !d.IsDir() && strings.HasSuffix(rel, ".rs") && rel != rustXmodMain && rel != "app/main.rs" {
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	})
	return out, err
}

func rustXmodBuild(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	dir := filepath.Join(tmp, id+".src")
	fx := filepath.Join(dir, "fixtures", "rust", id)
	src := filepath.Join(root, "combos", "rust", "xmod", "fixtures", id)
	err := filepath.WalkDir(src, func(path string, e os.DirEntry, err error) error {
		rel, rerr := filepath.Rel(src, path)
		if err != nil || rerr != nil || rel == rustXmodMain {
			return err
		}
		if e.IsDir() {
			return os.MkdirAll(filepath.Join(fx, rel), 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(fx, rel), b, 0o644)
	})
	if err != nil {
		return "", err
	}
	files := []string{}
	for rel, b := range extra {
		files = append(files, rel)
		if err := os.WriteFile(filepath.Join(fx, rel), b, 0o644); err != nil {
			return "", err
		}
	}
	sort.Strings(files)
	if err := os.WriteFile(filepath.Join(fx, rustXmodMain), wrapped, 0o644); err != nil {
		return "", err
	}
	if err := rustFlowMain(filepath.Join(fx, "app", "main.rs"), wrapped, files, true); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(filepath.Join(root, "harness"))
	if err != nil {
		return "", err
	}
	if err := os.Symlink(abs, filepath.Join(dir, "harness")); err != nil {
		return "", err
	}
	if err := rustToolchain(abs); err != nil {
		return "", err
	}
	target := filepath.Join(tmp, id+".target")
	linkEnv, err := rustLinkEnv(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	cmd := exec.Command("cargo", "build", "--offline", "--quiet", "--manifest-path", filepath.Join(fx, "Cargo.toml"))
	cmd.Env = rustBuildEnv(append(os.Environ(), linkEnv...), target, id)
	cmd.Dir = filepath.Dir(abs) // the repository: its rust-toolchain.toml says which toolchain builds
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stderr, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, stderr.Bytes())
	}
	return filepath.Join(target, "debug", id), nil
}
