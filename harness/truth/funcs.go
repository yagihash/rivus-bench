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
// `defer rt.P("<id>")()` probe (a range body: `rt.PB("<id>")`) is a function body (declaration, function literal, range-over-func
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
		var c *ast.CallExpr
		name := "P"
		switch st := b.List[0].(type) {
		case *ast.DeferStmt: // defer rt.P("<id>")()
			c, _ = st.Call.Fun.(*ast.CallExpr)
		case *ast.ExprStmt: // rt.PB("<id>"), the probe of a range body
			c, _ = st.X.(*ast.CallExpr)
			name = "PB"
		}
		if c == nil || len(c.Args) != 1 {
			return true
		}
		if s, ok := c.Fun.(*ast.SelectorExpr); !ok || s.Sel.Name != name {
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

// Projections is the per-function view of the runs (§2.4): for each activation of a
// function, the marks of that function only, in order, with the activation's own end.
// A function with a nested activation of itself (recursion) has the activations of a run
// joined, without an end. Equal sequences are merged; the decision sequences of the merged
// runs are kept, sorted. The result is keyed by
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
//
// A function's marks in a run are cut at each entry of the function (Act.Entry): the marks
// from one entry up to the next entry of the same function are one activation's sequence,
// with that activation's own end. An activation does not overlap another of the same
// function unless it is nested (recursion); a function with a nested activation in some
// run keeps the sequence of the whole run joined, without an end (see Joined).
func project(spans []funcSpan, runs []rt.Run) (map[string][]rt.CFGRun, error) {
	per := map[string][]rt.Run{}
	joined := Joined(runs)
	for _, r := range runs {
		if len(r.Lines) != len(r.Marks) {
			return nil, fmt.Errorf("run has %d marks and %d lines", len(r.Marks), len(r.Lines))
		}
		type mk struct{ pos, mark int }
		marks := map[string][]mk{} // by function: its marks with their position in the run
		for i, m := range r.Marks {
			id, err := funcOfLine(spans, r.Lines[i])
			if err != nil {
				return nil, err
			}
			marks[id] = append(marks[id], mk{i, m})
		}
		acts := map[string][]rt.Act{}
		for _, a := range r.Acts {
			acts[a.Callee] = append(acts[a.Callee], a)
		}
		for id := range marks {
			if len(acts[id]) == 0 {
				return nil, fmt.Errorf("mark in %s, which the run did not call", id)
			}
		}
		for id, as := range acts {
			if joined[id] { // recursion: one joined sequence, no end
				ms := []int{}
				for _, m := range marks[id] {
					ms = append(ms, m.mark)
				}
				per[id] = append(per[id], rt.Run{Marks: ms, Answered: r.Answered})
				continue
			}
			seen := map[string]bool{}
			for k, a := range as {
				hi := len(r.Marks)
				if k+1 < len(as) {
					hi = as[k+1].Entry
				}
				ms := []int{}
				for _, m := range marks[id] {
					if m.pos >= a.Entry && m.pos < hi {
						ms = append(ms, m.mark)
					}
				}
				if key := fmt.Sprint(ms, a.End); !seen[key] { // one decision sequence once per sequence
					seen[key] = true
					per[id] = append(per[id], rt.Run{Marks: ms, End: a.End, Answered: r.Answered})
				}
			}
		}
	}
	out := map[string][]rt.CFGRun{}
	for id, rs := range per {
		out[id] = rt.Merge(rs)
	}
	return out, nil
}

// Joined is the functions that have a nested activation of themselves in some run
// (recursion): their projected sequences join the activations (§2.4).
func Joined(runs []rt.Run) map[string]bool {
	j := map[string]bool{}
	for _, r := range runs {
		for _, a := range r.Acts {
			if a.Nested {
				j[a.Callee] = true
			}
		}
	}
	return j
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
