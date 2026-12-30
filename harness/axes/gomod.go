package axes

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/dirhash"
)

// The fixtures of the Go axes options, dep and depfield import a dependency each, which the root module must not require: it cannot be downloaded, so the go
// commands that load every module (`go mod tidy`, `go list -m all`) would fail in the whole repository. Each of these fixtures is a
// module of its own (go.mod, go.sum), with the root module by `replace` for the runtime, and the dependency is in a module cache that
// is committed outside axes/go (docs/SPEC.md §11): a user, and the take, set GOMODCACHE and nothing else. The cache has no zip file,
// only what a build reads: the extracted module, and its go.mod, .info and .ziphash under cache/download.

// GoModCache is the committed Go module cache, below the repository root.
const GoModCache = "harness/rt/go-modcache"

// goDep is a dependency in the cache and the axis whose fixtures import it. Its paths in the cache, the go.mod and go.sum of those
// fixtures and _meta.json come from it.
type goDep struct{ axis, module, version string }

var goDeps = []goDep{
	{"options", "example.invalid/rbhostdep", "v1.0.0"},
	{"dep", "example.invalid/rbcalldep", "v1.0.0"},
	{"depfield", "example.invalid/rbstoredep", "v1.0.0"},
}

// goDepOf is the dependency of the axis; false: the fixtures of the axis are not modules of their own.
func goDepOf(axis string) (goDep, bool) {
	i := slices.IndexFunc(goDeps, func(d goDep) bool { return d.axis == axis })
	if i < 0 {
		return goDep{}, false
	}
	return goDeps[i], true
}

// goOwnModule reports whether the Go fixture of the axis is a module of its own.
func goOwnModule(axis string) bool { _, ok := goDepOf(axis); return ok }

// file is the file of the dependency below the cache's download directory, by its extension.
func (d goDep) file(root, ext string) string {
	return filepath.Join(root, GoModCache, "cache", "download", filepath.FromSlash(d.module), "@v", d.version+ext)
}

// dir is where the sources of the dependency are.
func (d goDep) dir(root string) string {
	return filepath.Join(root, GoModCache, filepath.FromSlash(d.module)+"@"+d.version)
}

// goModCacheMeta is `mod_cache` of _meta.json: the cache, and the dependencies of the axes of the plan.
func goModCacheMeta(axes map[string][]string) map[string]any {
	mods := []map[string]any{}
	for _, d := range goDeps {
		if _, ok := axes[d.axis]; ok {
			mods = append(mods, map[string]any{"module": d.module, "version": d.version, "axes": []string{d.axis}})
		}
	}
	return map[string]any{"dir": GoModCache, "modules": mods}
}

// goModuleFiles are go.mod and go.sum of a fixture of the axis that is a module of its own, which is four directories below the root.
func goModuleFiles(root, axis string) (map[string][]byte, error) {
	d, ok := goDepOf(axis)
	if !ok {
		return nil, fmt.Errorf("the axis %s has no dependency", axis)
	}
	zip, err := os.ReadFile(d.file(root, ".ziphash"))
	if err != nil {
		return nil, err
	}
	mod, err := dirhash.H1([]string{"go.mod"}, func(string) ([]byte, error) { return os.ReadFile(d.file(root, ".mod")) })
	if err != nil {
		return nil, err
	}
	gomod := fmt.Sprintf("module %sapp\n\ngo 1.27\n\nrequire (\n\t%s %s\n\tgithub.com/yagihash/rivus-bench v0.0.0\n)\n\n"+
		"replace github.com/yagihash/rivus-bench => ../../../..\n", axis, d.module, d.version)
	gosum := fmt.Sprintf("%[1]s %[2]s %[3]s\n%[1]s %[2]s/go.mod %[4]s\n", d.module, d.version, strings.TrimSpace(string(zip)), mod)
	return map[string][]byte{"go.mod": []byte(gomod), "go.sum": []byte(gosum)}, nil
}

// goModuleEnv is the environment of a go command in a fixture that is a module of its own: the committed cache, and no network.
func goModuleEnv(absRoot string) []string {
	return append(os.Environ(), "GOMODCACHE="+filepath.Join(absRoot, GoModCache), "GOPROXY=off", "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local")
}
