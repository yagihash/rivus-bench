package repocheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The go commands that load every module work, with no network: in the root module, which must not require a module that cannot be
// downloaded, and in an app of combos/go/xmod, which requires the root module by `replace` and so has its requirements too.
func TestModulesLoadWithNoNetwork(t *testing.T) {
	for _, c := range []struct {
		dir  string
		args []string
	}{
		{"", []string{"mod", "tidy", "-diff"}},
		{"", []string{"list", "-m", "all"}},
		{"combos/go/xmod/fixtures/rangestmt--func-iterator/app", []string{"list", "-m", "all"}},
	} {
		cmd := exec.Command("go", c.args...)
		cmd.Dir = filepath.Join(root, c.dir)
		cmd.Env = append(os.Environ(), "GOPROXY=off", "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("go %v in %q: %v\n%s", c.args, c.dir, err, b)
		}
	}
}
