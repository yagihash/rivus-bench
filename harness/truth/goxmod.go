package truth

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// The Go fixture of combos/go/xmod (G17) is two modules, app/ (the fixture, the driver) and lib/ (the package of the callee), joined by
// the `replace` of app/go.mod. It is built like any combos fixture, with an overlay that stands the wrapped copies in place of
// app/fixture.go and of each file of lib/, except that the build runs in app/ (go build -C), with no network and no toolchain download
// (GOTOOLCHAIN=local, -mod=readonly: there is no go.sum).
//
// The positions are paths below the fixture's directory (app/fixture.go, lib/carrier/carrier.go). The probes already name their callees
// so; the runtime names the frame of the fixture file by its base name only, and goXmodLang gives it its path back (the frame
// paths are "trimmed to <id>" by this and by the suffix match of the runtime on the other files).

const goXmodFile = "app/fixture.go"

func goXmodLang(l Lang) Lang {
	l.File = goXmodFile
	l.Extras = func(dir string) ([]string, error) {
		files, err := goExtras(dir)
		var out []string
		for _, f := range files {
			if f != goXmodFile && f != "app/main.go" {
				out = append(out, f)
			}
		}
		return out, err
	}
	l.BuildExtra = goXmodBuild
	flowCalls := l.FlowCalls
	l.FlowCalls = func(bin string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		obs, strs, log, err := flowCalls(bin, sources)
		for _, cs := range log {
			for i := range cs {
				if cs[i].File == "fixture.go" {
					cs[i].File = goXmodFile
				}
			}
		}
		return obs, strs, log, err
	}
	return l
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// goXmodBuild builds combos/go/xmod/fixtures/<id> (id is <fixture>@xwork for a go.work fixture, which has a go.work and no replace); extra is the wrapped files of lib/ by path.
func goXmodBuild(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	fx := filepath.Join(abs, comboBase("go", setXmod), "fixtures", id)
	dir := filepath.Join(tmp, id+".src")
	replace := map[string]string{}
	files := map[string][]byte{goXmodFile: wrapped}
	for rel, w := range extra {
		files[rel] = w
	}
	for rel, w := range files {
		to := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(to, w, 0o644); err != nil {
			return "", err
		}
		replace[filepath.Join(fx, rel)] = to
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
	cmd := exec.Command("go", "build", "-C", filepath.Join(fx, "app"), "-gcflags=all=-l", "-overlay", overlayPath, "-mod=readonly", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=")
	if w := filepath.Join(fx, "go.work"); fileExists(w) { // the go.work form: the workspace joins the modules, there is no replace
		cmd.Env = append(cmd.Env, "GOWORK="+w)
	}
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, strings.TrimSpace(string(b)))
	}
	return bin, nil
}
