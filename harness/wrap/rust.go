package wrap

import (
	"fmt"
	"regexp"
	"strings"
)

// probeRust is the entry probe of a Rust function: `let _a = p("<id>");`, the first
// statement of a body (gen.FillProbesRust). The wrapper makes it `let _a = p("<id>").guard();`:
// the guard ends the activation when the function is left, by return or by an unwinding
// panic (§2.4), and `_a` is declared first, so it is dropped last.
var probeRust = regexp.MustCompile(`^\s*let _a = p\("[^"]*"\)(;)$`)

// Rust wraps a Rust fixture. The edit is inside the probe's own line, after the call of p, where no
// call site is, so the columns of the committed source come back unchanged; the map is still
// returned, as for the other languages.
func Rust(src []byte) ([]byte, *Map, error) {
	var edits []Edit
	for i, l := range strings.Split(string(src), "\n") {
		if m := probeRust.FindStringSubmatchIndex(l); m != nil {
			edits = append(edits, Edit{i + 1, m[2], 0, ".guard()"})
		} else if strings.Contains(l, "let _a = p(") {
			return nil, nil, fmt.Errorf("fixture.rs:%d: the probe must be `let _a = p(\"<id>\");` on a line of its own: %q", i+1, l)
		}
	}
	return Apply(src, edits)
}
