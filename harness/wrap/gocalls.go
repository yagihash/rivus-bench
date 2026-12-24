package wrap

import (
	"go/ast"
	"go/token"
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// The Go runtime reports a call by its line only (that of the opening parenthesis), so two calls of one
// line look alike. The copy that the take runs gives each of them a line of its own with a line directive
// around the parenthesis, and Resolve of package truth maps that line back to the one call. The line is
// k*rt.LineStep + the committed line, k counting the calls of the line from 1: it stays above any line of a
// fixture and below the compiler's largest line (1<<20-1).
const maxCalls = 1<<20/rt.LineStep - 1 // a line with more calls keeps its line, and an ambiguous call on it fails the take

// CallLines is the line the copy gives each call of a line that holds several. Calls of the runtime
// (rt.*) do not count, nor does the call a defer or go statement makes: the runtime does not report it
// at its parenthesis. wrap.Go and truth.Resolve both read it from the committed source.
func CallLines(fset *token.FileSet, f *ast.File) map[*ast.CallExpr]int {
	byLine := map[int][]*ast.CallExpr{}
	later := map[*ast.CallExpr]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			later[x.Call] = true
		case *ast.GoStmt:
			later[x.Call] = true
		case *ast.CallExpr:
			if !later[x] && !IsRT(x) {
				l := fset.Position(x.Lparen).Line
				byLine[l] = append(byLine[l], x)
			}
		}
		return true
	})
	out := map[*ast.CallExpr]int{}
	for l, cs := range byLine {
		if len(cs) < 2 || len(cs) > maxCalls || l >= rt.LineStep {
			continue
		}
		slices.SortFunc(cs, func(a, b *ast.CallExpr) int { return int(a.Lparen - b.Lparen) })
		for i, c := range cs {
			out[c] = (i+1)*rt.LineStep + l
		}
	}
	return out
}

// CommittedLine is the line of the committed source that a line the copy reports stands for.
func CommittedLine(line int) int { return line % rt.LineStep }

// IsRT reports whether the call is one of the runtime, rt.<Name>(...).
func IsRT(c *ast.CallExpr) bool {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && x.Name == "rt"
}
