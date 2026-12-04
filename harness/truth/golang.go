package truth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// GoLang is the Go part of the truth flow: each fixture is built to a binary, which
// runs once (no modes); Resolve restores the columns from the source with go/ast.
var GoLang = Lang{
	Name:    "go",
	File:    "fixture.go",
	Modes:   []string{"run"},
	Wrap:    wrap.Go,
	Build:   goBuild,
	Run:     goRun,
	Resolve: Resolve,
	Spans:   Projections,
	Meta:    goMeta,
	Flows:   goFlows,
}

// goFlows runs the value-flow variants of a built fixture with each source value (§4); the
// driver does the exploring and prints the sink traces.
func goFlows(bin string, sources []int) (FlowObs, error) {
	var ss []string
	for _, v := range sources {
		ss = append(ss, strconv.Itoa(v))
	}
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), driveTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-flows="+strings.Join(ss, ","))
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("flow check: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var o struct {
		Flows FlowObs `json:"flows"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &o); err != nil {
		return nil, fmt.Errorf("flow check output: %w", err)
	}
	return o.Flows, nil
}

// goBuild builds the fixture with its fixture.go replaced by the wrapped copy (go build -overlay),
// which stands in the temporary directory.
func goBuild(root, id, tmp string, wrapped []byte) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(tmp, id+".src")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	copyPath := filepath.Join(dir, "fixture.go")
	if err := os.WriteFile(copyPath, wrapped, 0o644); err != nil {
		return "", err
	}
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": {filepath.Join(abs, "fixtures", "go", id, "fixture.go"): copyPath}})
	if err != nil {
		return "", err
	}
	overlayPath := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
		return "", err
	}
	bin := filepath.Join(tmp, id)
	cmd := exec.Command("go", "build", "-gcflags=all=-l", "-overlay", overlayPath, "-o", bin, "./fixtures/go/"+id)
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
	return Canon(map[string]any{"asserts": nil, "flow_sources": FlowSources, "k_loop_bound": gen.K, "lang": "go", "lang_version": "go" + string(m[1]),
		"max_d": gen.MaxD, "schema": 1, "toolchain": strings.TrimSpace(string(ver))})
}
