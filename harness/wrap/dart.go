package wrap

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// The wrapper that records how each call of a Dart function ends (§2.4), added to a copy at
// take-truth time. The committed fixture holds the entry probe `p('<id>');` as the first
// statement of a body and `=> <expr> // @p <from>-<to> <id>` for an expression body (gen.ExprMark).
const (
	// probeTail goes where the body's closing brace was (the first `}` of its line).
	probeTail = "} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }"
	// the exit hook of an expression body, around the expression
	exprBefore = "px(p('%s'), () => "
	exprAfter  = ")"
)

var (
	probeLine = regexp.MustCompile(`^(\s*)p\('([^']*)'\);$`)
)

// Dart wraps a Dart fixture: a body gets `final $a = p(id); try {` and
// `} catch (_) {…} finally {…}` before its closing brace, an expression body becomes
// `px(p(id), () => expr)`. No line moves; columns after an edit on a line move, which the
// returned map undoes.
func Dart(src []byte) ([]byte, *Map, error) {
	lines := strings.Split(string(src), "\n")
	var edits []Edit
	for i, l := range lines {
		if m := probeLine.FindStringSubmatch(l); m != nil {
			end := gen.BodyEnd(lines, i)
			if end < 0 {
				return nil, nil, fmt.Errorf("fixture.dart:%d: the closing brace of the body must start its line", i+1)
			}
			edits = append(edits,
				Edit{i + 1, len(m[1]), len(l) - len(m[1]), "final $a = p('" + m[2] + "'); try {"},
				Edit{end + 1, strings.Index(lines[end], "}"), 1, probeTail})
			continue
		}
		// the expression body marked at the end of the line (gen.ExprMark)
		if m := gen.ExprMark.FindStringSubmatch(l); m != nil {
			from, _ := strconv.Atoi(m[1])
			to, _ := strconv.Atoi(m[2])
			if from > to || to > len(l) {
				return nil, nil, fmt.Errorf("fixture.dart:%d: bad expression marker", i+1)
			}
			edits = append(edits, Edit{i + 1, from, 0, fmt.Sprintf(exprBefore, m[3])}, Edit{i + 1, to, 0, exprAfter})
		}
	}
	return Apply(src, edits)
}
