package axes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/dirhash"
)

// The fixtures of the Go axis options import a dependency, which the root module must not require: it cannot be downloaded, so the go
// commands that load every module (`go mod tidy`, `go list -m all`) would fail in the whole repository. Each of these fixtures is a
// module of its own (go.mod, go.sum), with the root module by `replace` for the runtime, and the dependency is in a module cache that
// is committed outside axes/go (docs/SPEC.md §11): a user, and the take, set GOMODCACHE and nothing else. The cache has no zip file,
// only what a build reads: the extracted module, and its go.mod, .info and .ziphash under cache/download.

// GoModCache is the committed Go module cache, below the repository root.
const GoModCache = "harness/rt/go-modcache"

// The dependency of the axis options. Its paths in the cache, the go.mod and go.sum of the fixtures and _meta.json come from these.
const (
	goDepModule  = "example.invalid/rbhostdep"
	goDepVersion = "v1.0.0"
)

// goOwnModule reports whether the Go fixture of the axis is a module of its own.
func goOwnModule(axis string) bool { return axis == "options" }

// goDepFile is the file of the dependency below the cache's download directory, by its extension.
func goDepFile(root, ext string) string {
	return filepath.Join(root, GoModCache, "cache", "download", filepath.FromSlash(goDepModule), "@v", goDepVersion+ext)
}

// goDepDir is where the sources of the dependency are.
func goDepDir(root string) string {
	return filepath.Join(root, GoModCache, filepath.FromSlash(goDepModule)+"@"+goDepVersion)
}

// goModuleFiles are go.mod and go.sum of a fixture that is a module of its own, which is four directories below the root.
func goModuleFiles(root string) (map[string][]byte, error) {
	zip, err := os.ReadFile(goDepFile(root, ".ziphash"))
	if err != nil {
		return nil, err
	}
	mod, err := dirhash.H1([]string{"go.mod"}, func(string) ([]byte, error) { return os.ReadFile(goDepFile(root, ".mod")) })
	if err != nil {
		return nil, err
	}
	gomod := fmt.Sprintf("module optionsapp\n\ngo 1.27\n\nrequire (\n\t%s %s\n\tgithub.com/yagihash/rivus-bench v0.0.0\n)\n\n"+
		"replace github.com/yagihash/rivus-bench => ../../../..\n", goDepModule, goDepVersion)
	gosum := fmt.Sprintf("%[1]s %[2]s %[3]s\n%[1]s %[2]s/go.mod %[4]s\n", goDepModule, goDepVersion, strings.TrimSpace(string(zip)), mod)
	return map[string][]byte{"go.mod": []byte(gomod), "go.sum": []byte(gosum)}, nil
}

// goModuleEnv is the environment of a go command in a fixture that is a module of its own: the committed cache, and no network.
func goModuleEnv(absRoot string) []string {
	return append(os.Environ(), "GOMODCACHE="+filepath.Join(absRoot, GoModCache), "GOPROXY=off", "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local")
}
