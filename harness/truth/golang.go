package truth

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// GoLang is the Go part of the truth flow: each fixture is built to a binary, which
// runs once (no modes); Resolve restores the columns from the source with go/ast.
var GoLang = Lang{
	Name:    "go",
	File:    "fixture.go",
	Modes:   []string{"run"},
	Build:   goBuild,
	Run:     goRun,
	Resolve: Resolve,
	Spans:   Projections,
	Meta:    goMeta,
}

func goBuild(root, id, tmp string, _ []byte) (string, error) {
	bin := filepath.Join(tmp, id)
	cmd := exec.Command("go", "build", "-gcflags=all=-l", "-o", bin, "./fixtures/go/"+id)
	cmd.Dir = root
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, b)
	}
	return bin, nil
}

func goRun(bin, _ string, fresh bool) ([]rt.Run, error) {
	if !fresh {
		return drive(bin)
	}
	return Walk(func(p []bool) (rt.Run, error) {
		rs, err := drive(bin, "-seq", rt.FormatSeq(p))
		if err != nil || len(rs) != 1 {
			return rt.Run{}, fmt.Errorf("-seq %q: %v (%d runs)", rt.FormatSeq(p), err, len(rs))
		}
		return rs[0], nil
	})
}

var goLine = regexp.MustCompile(`(?m)^go\s+(\S+)\s*$`)

// goMeta is truth/go/_meta.json.
func goMeta(root string) ([]byte, error) {
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	m := goLine.FindSubmatch(mod)
	if m == nil {
		return nil, fmt.Errorf("go.mod has no go line")
	}
	ver, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return nil, err
	}
	return Canon(map[string]any{"asserts": nil, "k_loop_bound": gen.K, "lang": "go", "lang_version": "go" + string(m[1]),
		"max_d": gen.MaxD, "schema": 1, "toolchain": strings.TrimSpace(string(ver))})
}
