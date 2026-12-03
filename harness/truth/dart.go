package truth

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The Dart truth is taken like the Go one (§2.3, §2.4) with the Dart SDK only. The
// driver (harness/rt/dart/rt.dart) reports the real column of every call site from the
// stack trace, so nothing is restored from the source. Each fixture is compiled once to
// a kernel file (`dart compile kernel`), which is then run in both assert modes and,
// for fresh_process rows, once per sequence.

// A dartConstruct says whether the source text from a call site's position on (the rest
// of the line) is the construct that makes the implicit call of one kind. A kind is
// added here together with the template that needs it (like `constructs` for Go).
type dartConstruct func(text string, e Edge) bool

var dartConstructs = map[string]dartConstruct{}

type dartEdge struct {
	Edge
	Col int
}

func (e dartEdge) key() string {
	return fmt.Sprint(e.Line, ":", e.Col, " ", e.Callee, " ", e.Via, " ", e.ViaEntry)
}

// calleeName is the last word of a callee id "file:line:col T.m": the name written at
// a call.
func calleeName(callee string) string {
	n := callee[strings.LastIndex(callee, " ")+1:]
	return n[strings.LastIndex(n, ".")+1:]
}

// explicitCall reports whether text, the source from a site on, is a call of the callee:
// [qualifier.]name[<type args>](
func explicitCall(text, callee string) bool {
	re := regexp.MustCompile(`^(?:[\w$]+\s*\.\s*|new\s+|const\s+)*` + regexp.QuoteMeta(calleeName(callee)) + `\s*(?:<[^>()]*>)?\s*\(`)
	return re.MatchString(text)
}

// ResolveDart classifies the observed edges (§2.3, checked both ways). An edge is
// explicit when it has no via and the source at its position is a call of its callee.
// Every other edge is implicit: exactly one kind listed in the row must claim the
// source at its position; a listed kind that no edge uses fails.
func ResolveDart(src []byte, kinds []string, edges []dartEdge) ([]Resolved, error) {
	for _, k := range kinds {
		if dartConstructs[k] == nil {
			return nil, fmt.Errorf("implicit_calls: unknown kind %q", k)
		}
	}
	lines := strings.Split(string(src), "\n")
	var out []Resolved
	used := map[string]bool{}
	for _, e := range edges {
		at := fmt.Sprintf("%s (site fixture.dart:%d:%d)", e.Callee, e.Line, e.Col)
		if e.Line < 1 || e.Line > len(lines) || e.Col < 1 || e.Col > len(lines[e.Line-1])+1 {
			return nil, fmt.Errorf("%s: the site is outside the fixture", at)
		}
		text := lines[e.Line-1][e.Col-1:]
		r := Resolved{Edge: e.Edge, Col: e.Col}
		if e.Via != "" || !explicitCall(text, e.Callee) {
			r.Implicit = true
			var ks []string
			for _, k := range kinds {
				if dartConstructs[k](text, e.Edge) {
					ks = append(ks, k)
				}
			}
			if len(ks) != 1 {
				return nil, fmt.Errorf("%s: an observed implicit call that %d of the implicit_calls kinds %v claim, need exactly one", at, len(ks), kinds)
			}
			r.Kind = ks[0]
			used[r.Kind] = true
		}
		out = append(out, r)
	}
	var missing []string
	for _, k := range kinds {
		if !used[k] {
			missing = append(missing, k)
		}
	}
	if sort.Strings(missing); len(missing) > 0 {
		return nil, fmt.Errorf("implicit_calls %v listed but not observed", missing)
	}
	return out, nil
}

func dartEdges(runs []rt.Run) (edges []dartEdge, entry string) {
	seen := map[string]bool{}
	for _, r := range runs {
		for _, c := range r.Calls {
			if c.File == "" { // called by the driver: the fixture's entry function
				entry = c.Callee
				continue
			}
			e := dartEdge{Edge{Line: c.Line, Callee: c.Callee, Via: c.Via, ViaEntry: c.ViaEntry}, c.Col}
			if !seen[e.key()] {
				seen[e.key()] = true
				edges = append(edges, e)
			}
		}
	}
	return
}

// Asserts is the one view of the program of a run: Dart's `assert` runs only with
// --enable-asserts.
const (
	modeAsserts   = "asserts"
	modeNoAsserts = "no_asserts"
)

// DartFixture builds the cfg and calls lines of one Dart fixture from its runs with
// asserts enabled (the primary truth) and without. When the two differ, the cfg line
// also carries "modes": {"asserts": runs, "no_asserts": runs}, and a calls line seen in
// one mode only carries "modes": [that mode] (§2.4, §3).
func DartFixture(id, src string, row table.Row, withAsserts, without []rt.Run) (cfg, calls []byte, err error) {
	ea, entry := dartEdges(withAsserts)
	eb, entryB := dartEdges(without)
	if entry == "" || entry != entryB {
		return nil, nil, fmt.Errorf("%s: the driver called no fixture function (or a different one without asserts)", id)
	}
	// resolve the union once, so that a kind seen in one mode only still counts
	var union []dartEdge
	inA, inB := map[string]bool{}, map[string]bool{}
	for _, e := range ea {
		inA[e.key()] = true
		union = append(union, e)
	}
	for _, e := range eb {
		inB[e.key()] = true
		if !inA[e.key()] {
			union = append(union, e)
		}
	}
	res, err := ResolveDart([]byte(src), row.ImplicitCalls, union)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", id, err)
	}
	calls, err = callLines(id, "fixture.dart", res, func(i int) map[string]any {
		k := union[i].key()
		switch {
		case inA[k] && !inB[k]:
			return map[string]any{"modes": []string{modeAsserts}}
		case inB[k] && !inA[k]:
			return map[string]any{"modes": []string{modeNoAsserts}}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	m := map[string]any{"fixture": id, "func": entry, "runs": cfgRuns(withAsserts)}
	if !reflect.DeepEqual(cfgRuns(withAsserts), cfgRuns(without)) {
		m["modes"] = map[string]any{modeAsserts: cfgRuns(withAsserts), modeNoAsserts: cfgRuns(without)}
	}
	cfg, err = Canon(m)
	return cfg, calls, err
}

var (
	sdkLine     = regexp.MustCompile(`(?m)^\s*sdk:\s*['"]?(?:\^|>=)?\s*(\d+\.\d+\.\d+)`)
	dartVerRe   = regexp.MustCompile(`Dart SDK version: (\d+\.\d+\.\d+\S*) \((\w+)\)`)
	pubspecAt   = []string{"fixtures/dart/pubspec.yaml", "grammar/dart/pubspec.yaml"}
	dartAsserts = "enabled"
)

// DartMeta is truth/dart/_meta.json. lang_version is the SDK lower bound of the pubspec
// that pins the language: fixtures/dart/pubspec.yaml if there is one, else the one of
// the grammar lister. The toolchain is `dart --version` without its date and platform
// (the truth must not depend on the platform).
func DartMeta(root string) ([]byte, error) {
	var ver string
	for _, p := range pubspecAt {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			continue
		}
		m := sdkLine.FindSubmatch(b)
		if m == nil {
			return nil, fmt.Errorf("%s has no sdk constraint", p)
		}
		ver = string(m[1])
		break
	}
	if ver == "" {
		return nil, fmt.Errorf("no pubspec.yaml with the SDK constraint (%v)", pubspecAt)
	}
	out, err := exec.Command("dart", "--version").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("dart --version: %w", err)
	}
	m := dartVerRe.FindSubmatch(out)
	if m == nil {
		return nil, fmt.Errorf("cannot read the version from %q", out)
	}
	return Canon(map[string]any{"asserts": dartAsserts, "k_loop_bound": gen.K, "lang": "dart", "lang_version": ver,
		"max_d": gen.MaxD, "schema": 1, "toolchain": string(m[1]) + " (" + string(m[2]) + ")"})
}

// exploreDart runs the compiled fixture in one assert mode.
func exploreDart(dill string, asserts, fresh bool) ([]rt.Run, error) {
	args := []string{"run"}
	if asserts {
		args = append(args, "--enable-asserts")
	}
	args = append(args, dill)
	if !fresh {
		return drive("dart", args...)
	}
	return Walk(func(p []bool) (rt.Run, error) {
		rs, err := drive("dart", append(append([]string{}, args...), "--seq", rt.FormatSeq(p))...)
		if err != nil || len(rs) != 1 {
			return rt.Run{}, fmt.Errorf("--seq %q: %v (%d runs)", rt.FormatSeq(p), err, len(rs))
		}
		return rs[0], nil
	})
}

// TakeDart compiles and runs every fixture under fixtures/dart and returns the truth
// files (name relative to truth/dart -> content).
func TakeDart(root string) (map[string][]byte, error) {
	rows, err := table.Load(filepath.Join(root, "templates", "dart", "table.json"))
	if err != nil {
		return nil, err
	}
	byID := map[string]table.Row{}
	for _, r := range rows {
		if r.State == "template" {
			byID[gen.ID(r)] = r
		}
	}
	ents, err := os.ReadDir(filepath.Join(root, "fixtures", "dart"))
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range ents {
		if e.IsDir() {
			ids = append(ids, e.Name())
		}
	}
	tmp, err := os.MkdirTemp("", "take-truth-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	type out struct{ cfg, calls []byte }
	outs := make([]out, len(ids))
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			row, ok := byID[id]
			if !ok {
				errs[i] = fmt.Errorf("%s: fixture has no template row in the table", id)
				return
			}
			dill := filepath.Join(tmp, id+".dill")
			cmd := exec.Command("dart", "compile", "kernel", "-o", dill, filepath.Join(root, "fixtures", "dart", id, "main.dart"))
			var stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stderr, &stderr
			if err := cmd.Run(); err != nil {
				errs[i] = fmt.Errorf("%s: compile: %w\n%s", id, err, stderr.Bytes())
				return
			}
			a, err := exploreDart(dill, true, row.FreshProcess)
			if err != nil {
				errs[i] = fmt.Errorf("%s: %w", id, err)
				return
			}
			b, err := exploreDart(dill, false, row.FreshProcess)
			if err != nil {
				errs[i] = fmt.Errorf("%s (no asserts): %w", id, err)
				return
			}
			src, err := os.ReadFile(filepath.Join(root, "fixtures", "dart", id, "fixture.dart"))
			if err != nil {
				errs[i] = err
				return
			}
			outs[i].cfg, outs[i].calls, errs[i] = DartFixture(id, string(src), row, a, b)
		}()
	}
	wg.Wait()
	files := map[string][]byte{}
	var msgs []string
	for i, id := range ids {
		if errs[i] != nil {
			msgs = append(msgs, errs[i].Error())
			continue
		}
		files[id+".cfg.jsonl"], files[id+".calls.jsonl"] = outs[i].cfg, outs[i].calls
	}
	if len(msgs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}
	if files["_meta.json"], err = DartMeta(root); err != nil {
		return nil, err
	}
	return files, nil
}
