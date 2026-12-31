package truth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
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
	FlowCalls:    goFlowCalls,
	Extras:       goExtras,
	BuildExtra:   goBuildExtra,
	ResolveFiles: ResolveGoFiles,
}

// goExtras lists the .go files of a combo fixture's directory besides fixture.go and the driver main.go (the file carrier.go of the
// package, the package carrier/carrier.go), as paths below it.
func goExtras(dir string) ([]string, error) {
	out, err := extraFiles(dir)
	for i := range out {
		out[i] = filepath.ToSlash(out[i])
	}
	return out, err
}

// goBuildExtra builds a fixture of the combos set; goBuildIn wraps its other files itself (the extra map is for the other languages).
func goBuildExtra(root, id, tmp string, wrapped []byte, _ map[string][]byte) (string, error) {
	return goBuildIn(filepath.Join("combos", "go", "fixtures"), root, id, tmp, wrapped)
}

// ResolveGoFiles is Resolve for a combo fixture of several files: the edges of each file are resolved against that file's source, and
// come back in the order given. srcs are the sources by path, main is the fixture's own file.
func ResolveGoFiles(srcs map[string][]byte, main string, kinds []string, edges []Edge) ([]Resolved, error) {
	out := make([]Resolved, len(edges))
	var all [][]byte
	for _, f := range sortedKeys(srcs) {
		all = append(all, srcs[f])
	}
	fields := funcFields(token.NewFileSet(), all...)
	byFile := map[string][]int{}
	for i, e := range edges {
		f := e.File
		if f == "" {
			f = main
		}
		byFile[f] = append(byFile[f], i)
	}
	for _, f := range sortedKeys(byFile) {
		src, ok := srcs[f]
		if !ok {
			return nil, fmt.Errorf("no source of %s", f)
		}
		var es []Edge
		for _, i := range byFile[f] {
			es = append(es, edges[i])
		}
		rs, err := resolveGo(src, kinds, es, fields)
		if ne := (*NotObservedError)(nil); errors.As(err, &ne) {
			err = nil // a kind another file uses is observed there
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for j, i := range byFile[f] {
			out[i] = rs[j]
		}
	}
	// the kinds that no file observed
	used := map[string]bool{}
	for _, r := range out {
		used[r.Kind] = true
	}
	var missing []string
	for _, k := range kinds {
		if !used[k] {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return out, &NotObservedError{Kinds: missing}
	}
	return out, nil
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
	for _, fn := range sortedKeys(log) { // the log is by variant, and the driver runs the function of that name
		if err := CheckDriverCalls(fn, log[fn]); err != nil {
			return nil, nil, nil, fmt.Errorf("%s: %w", fn, err)
		}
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
		return nil, nil, fmt.Errorf("flow check: %w: %s", limitErr(ctx, err), strings.TrimSpace(stderr.String()))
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
	cmd := exec.Command("go", "build", "-buildvcs=false", "-gcflags=all=-l", "-overlay", overlayPath, "-o", bin, "./"+filepath.ToSlash(dir0)+"/"+id)
	cmd.Dir = root
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, b)
	}
	return bin, nil
}

// CheckDriverCalls is the rule for a Go call that has no file (no frame of the fixture and no `go` statement above it): it is the
// driver's call only when its callee is fn, the function that the driver was running. Any other one was run by std on a goroutine of its
// own (time.AfterFunc): it has no site, so the takes, which skip the driver's call, would lose it, and the take must fail. A call of the
// package initialization (Init) has no driver above it and is left to the resolver. Every Go take checks its calls here before it skips any:
// goRun (the base set), goFlowCalls (axes, codegen, combos, stdlib) and the programs take. A call of fn itself that std makes cannot be told
// from the driver's.
func CheckDriverCalls(fn string, calls []rt.Call) error {
	for _, c := range calls {
		if _, name, _ := strings.Cut(c.Callee, " "); c.File == "" && !c.Init && name != fn {
			return fmt.Errorf("the call of %s has no frame of the fixture and is not the driver's call of %s: std ran it on a goroutine of its own, so it has no site", c.Callee, fn)
		}
	}
	return nil
}

// goEntry is the function of a base fixture that its driver runs (harness/gen/driver.tmpl).
const goEntry = "fixture"

func goRun(bin, _ string, fresh bool) ([]rt.Run, error) {
	runs, err := goDrive(bin, fresh)
	if err != nil {
		return nil, err
	}
	for _, r := range runs {
		if err := CheckDriverCalls(goEntry, r.Calls); err != nil {
			return nil, err
		}
	}
	return runs, nil
}

func goDrive(bin string, fresh bool) ([]rt.Run, error) {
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
	cmd := exec.Command("go", "build", "-C", filepath.Join(fx, "app"), "-gcflags=all=-l", "-overlay", overlayPath, "-buildvcs=false", "-mod=readonly", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=")
	if w := filepath.Join(fx, "go.work"); fileExists(w) { // the go.work form: the workspace joins the modules, there is no replace
		cmd.Env = append(cmd.Env, "GOWORK="+w)
	}
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, strings.TrimSpace(string(b)))
	}
	return bin, nil
}
