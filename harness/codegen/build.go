package codegen

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/yagihash/rivus-bench/harness/truth"
)

// The builds of the take. Each stands the wrapped copies in place of the committed files and builds the fixture as the other sets do.

// goBuild builds the fixture with its fixture.go and each other Go file replaced by the wrapped copy (go build -overlay): the package of a
// fixture has the hand-written file, the generated one and the driver.
func goBuild(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(tmp, id+".src")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	fx := filepath.Join(abs, "codegen", "go", "fixtures", id)
	replace := map[string]string{}
	all := map[string][]byte{"fixture.go": wrapped} // the hand-written file is one of the files of the overlay
	for name, b := range extra {
		all[name] = b
	}
	for _, name := range sortedKeys(all) {
		to := filepath.Join(dir, filepath.Base(name))
		if err := os.WriteFile(to, all[name], 0o644); err != nil {
			return "", err
		}
		replace[filepath.Join(fx, name)] = to
	}
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": replace})
	if err != nil {
		return "", err
	}
	overlayPath := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
		return "", err
	}
	bin := filepath.Join(tmp, id)
	cmd := exec.Command("go", "build", "-buildvcs=false", "-gcflags=all=-l", "-overlay", overlayPath, "-o", bin, "./codegen/go/fixtures/"+id)
	cmd.Dir = root
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, b)
	}
	return bin, nil
}

// dartBuild builds the wrapped fixture and its part files with truth.DartLang.BuildExtra, which reads the driver from
// <root>/combos/dart/fixtures/<id> and links <root>/harness: it gets a root of its own below tmp that has just these two.
func dartBuild(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	stage := filepath.Join(tmp, id+".root")
	fx := filepath.Join(stage, "combos", "dart", "fixtures", id)
	if err := os.MkdirAll(fx, 0o755); err != nil {
		return "", err
	}
	main, err := os.ReadFile(filepath.Join(abs, "codegen", "dart", "fixtures", id, "main.dart"))
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(fx, "main.dart"), main, 0o644); err != nil {
		return "", err
	}
	if err := os.Symlink(filepath.Join(abs, "harness"), filepath.Join(stage, "harness")); err != nil {
		return "", err
	}
	return truth.DartLang.BuildExtra(stage, id, tmp, wrapped, extra)
}

// rustBuild builds the wrapped fixture with truth.RustLang.Build, which copies the fixture's directory (Cargo.toml, main.rs and the
// pm/ crate of a derive) from <root>/fixtures/rust/<id>, links <root>/harness and runs the toolchain of <root>/rust-toolchain.toml: it
// gets a root of its own below tmp that has just these.
func rustBuild(root, id, tmp string, wrapped []byte, _ map[string][]byte) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	stage := filepath.Join(tmp, id+".root")
	from, to := filepath.Join(abs, "codegen", "rust", "fixtures", id), filepath.Join(stage, "fixtures", "rust", id)
	err = filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		rel, rerr := filepath.Rel(from, p)
		if err != nil || rerr != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), b, 0o644)
	})
	if err != nil {
		return "", err
	}
	for _, name := range []string{"harness", "rust-toolchain.toml"} {
		if err := os.Symlink(filepath.Join(abs, name), filepath.Join(stage, name)); err != nil {
			return "", err
		}
	}
	return truth.RustLang.Build(stage, id, tmp, wrapped)
}
