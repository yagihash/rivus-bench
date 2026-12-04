package truth

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// funcSpan is the body of one function of a fixture, with the id its probe was given.
type funcSpan struct {
	id         string
	start, end int // first and last line of the body, braces included
}

// funcSpans lists the functions of a fixture: every block whose first statement is a
// `defer rt.P("<id>")()` probe is a function body (declaration, function literal, range-over-func
// loop body, §2.3), and <id> is its callee id in the calls truth.
func funcSpans(src []byte) ([]funcSpan, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		return nil, err
	}
	var out []funcSpan
	var bad error
	ast.Inspect(f, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockStmt)
		if !ok || len(b.List) == 0 {
			return true
		}
		d, ok := b.List[0].(*ast.DeferStmt)
		if !ok {
			return true
		}
		c, ok := d.Call.Fun.(*ast.CallExpr) // defer rt.P("<id>")()
		if !ok || len(c.Args) != 1 {
			return true
		}
		if s, ok := c.Fun.(*ast.SelectorExpr); !ok || s.Sel.Name != "P" {
			return true
		}
		lit, ok := c.Args[0].(*ast.BasicLit)
		if !ok {
			return true
		}
		id, err := strconv.Unquote(lit.Value)
		if err != nil {
			bad = err
			return false
		}
		out = append(out, funcSpan{id, fset.Position(b.Lbrace).Line, fset.Position(b.Rbrace).Line})
		return true
	})
	return out, bad
}

// funcOfLine is the function a mark at the given line belongs to: the innermost body
// that holds the line. A line that is the first or last line of a body is refused, since
// the line alone cannot say whether the mark is inside or outside (the templates keep
// every rt.T on a line of its own).
func funcOfLine(spans []funcSpan, line int) (string, error) {
	best := -1
	for i, s := range spans {
		if line < s.start || line > s.end {
			continue
		}
		if line == s.start || line == s.end {
			return "", fmt.Errorf("rt.T on line %d, which opens or closes the body of %s", line, s.id)
		}
		if best < 0 || s.end-s.start < spans[best].end-spans[best].start {
			best = i
		}
	}
	if best < 0 {
		return "", fmt.Errorf("rt.T on line %d is in no probed function", line)
	}
	return spans[best].id, nil
}

// Projections is the per-function view of the runs (§2.4): for each function activated
// in a run, the marks of that function only, in order. Several activations of a function
// in one run (calls in a loop, recursion) give one sequence, the activations joined in
// the order their marks were made. Runs with the same projection are merged; the
// decision sequences of the merged runs are kept, sorted. The result is keyed by
// function id.
func Projections(src []byte, runs []rt.Run) (map[string][]rt.CFGRun, error) {
	spans, err := funcSpans(src)
	if err != nil {
		return nil, err
	}
	return project(spans, runs)
}

// project is Projections once the bodies of the fixture are known; the languages differ
// in finding them only.
func project(spans []funcSpan, runs []rt.Run) (map[string][]rt.CFGRun, error) {
	per := map[string][]rt.Run{}
	for _, r := range runs {
		if len(r.Lines) != len(r.Marks) {
			return nil, fmt.Errorf("run has %d marks and %d lines", len(r.Marks), len(r.Lines))
		}
		proj := map[string][]int{}
		for _, c := range r.Calls { // activated functions, also those without a mark
			proj[c.Callee] = []int{}
		}
		for i, m := range r.Marks {
			id, err := funcOfLine(spans, r.Lines[i])
			if err != nil {
				return nil, err
			}
			if _, ok := proj[id]; !ok {
				return nil, fmt.Errorf("mark %d is in %s, which the run did not call", m, id)
			}
			proj[id] = append(proj[id], m)
		}
		for id, ms := range proj {
			per[id] = append(per[id], rt.Run{Marks: ms, Answered: r.Answered})
		}
	}
	out := map[string][]rt.CFGRun{}
	for id, rs := range per {
		out[id] = rt.Merge(rs) // End is "" in all of them: the key is the projected marks
	}
	return out, nil
}

// sortedIDs returns the keys of m in order.
func sortedIDs(m map[string][]rt.CFGRun) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
