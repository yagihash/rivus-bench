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
	Select:  goSelect,
	Meta:    goMeta,
	Flows:   goFlows,
	// FlowCalls is for the combos set (combos.go)
	FlowCalls: goFlowCalls,
}

// goFlows runs the value-flow variants of a built fixture with each source value (§4); the
// driver does the exploring and prints the sink traces.
func goFlows(bin string, sources []int, only string) (FlowObs, FlowStrObs, error) {
	return goFlowsEnv(bin, sources, only, nil)
}

// goFlowCalls is goFlows that also returns the call log of each variant (rt.FlowCallsEnv), over all its runs and source values.
func goFlowCalls(bin string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
	f, err := os.CreateTemp("", "flow-calls-")
	if err != nil {
		return nil, nil, nil, err
	}
	f.Close()
	defer os.Remove(f.Name())
	obs, strs, err := goFlowsEnv(bin, sources, "", []string{rt.FlowCallsEnv + "=" + f.Name()})
	if err != nil {
		return nil, nil, nil, err
	}
	b, err := os.ReadFile(f.Name())
	if err != nil {
		return nil, nil, nil, err
	}
	var log map[string][]rt.Call
	if err := json.Unmarshal(b, &log); err != nil {
		return nil, nil, nil, fmt.Errorf("flow check call log: %w", err)
	}
	return obs, strs, log, nil
}

func goFlowsEnv(bin string, sources []int, only string, env []string) (FlowObs, FlowStrObs, error) {
	var ss []string
	for _, v := range sources {
		ss = append(ss, strconv.Itoa(v))
	}
	arg := strings.Join(ss, ",")
	if only != "" { // the fresh-process mode: one source value and one variant (§4.3)
		arg += ":" + only
	}
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), driveTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-flows="+arg)
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, nil, fmt.Errorf("flow check: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var o struct {
		Flows   FlowObs    `json:"flows"`
		Strings FlowStrObs `json:"strings"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &o); err != nil {
		return nil, nil, fmt.Errorf("flow check output: %w", err)
	}
	return o.Flows, o.Strings, nil
}

// goBuild builds the fixture with its fixture.go replaced by the wrapped copy (go build -overlay),
// which stands in the temporary directory.
func goBuild(root, id, tmp string, wrapped []byte) (string, error) {
	return goBuildIn(filepath.Join("fixtures", "go"), root, id, tmp, wrapped)
}

// goBuildIn is goBuild for the fixture in the directory dir0/<id> of the module (fixtures/go, or combos/go/fixtures).
func goBuildIn(dir0, root, id, tmp string, wrapped []byte) (string, error) {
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
	replace := map[string]string{filepath.Join(abs, dir0, id, "fixture.go"): copyPath}
	// the packages of its own (ImportSpec) are wrapped as well: their init functions are probed
	extras, err := extraFiles(filepath.Join(root, dir0, id))
	if err != nil {
		return "", err
	}
	for _, rel := range extras {
		src, err := os.ReadFile(filepath.Join(root, dir0, id, rel))
		if err != nil {
			return "", err
		}
		w, _, err := wrap.Go(src)
		if err != nil {
			return "", fmt.Errorf("%s: wrap: %w", rel, err)
		}
		to := filepath.Join(dir, "extra", rel)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(to, w, 0o644); err != nil {
			return "", err
		}
		replace[filepath.Join(abs, dir0, id, rel)] = to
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
	cmd := exec.Command("go", "build", "-gcflags=all=-l", "-overlay", overlayPath, "-o", bin, "./"+filepath.ToSlash(dir0)+"/"+id)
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

// extraFiles lists the Go files of a fixture directory besides fixture.go and the driver
// main.go: the packages the template added (gen.splitFiles), as paths relative to the directory.
func extraFiles(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		rel, _ := filepath.Rel(dir, p)
		if err == nil && !d.IsDir() && strings.HasSuffix(rel, ".go") && rel != "fixture.go" && rel != "main.go" {
			out = append(out, rel)
		}
		return err
	})
	return out, err
}
