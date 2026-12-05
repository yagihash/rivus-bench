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

// threadRust is a call of std's thread entry as the fixtures write it: `std::thread::spawn(` or
// `std::thread::scope(`. The wrapper replaces `std::thread` with `crate::rt`, so the call goes to the
// harness wrapper of §2.7, which hands the per-thread state to the child. The call starts at the same
// column in both texts, and that column is the spawn site. `s.spawn(..)` on the scope handle needs no edit:
// the handle is the wrapper's. Any other use of `thread::` (a `use`, `thread::Builder`) cannot be
// wrapped by text and is an error.
var threadRust = regexp.MustCompile(`\bstd::thread::(?:spawn|scope)\s*\(`)

// Rust wraps a Rust fixture. The probe edit (`.guard()`) is inside the probe's own line, after the call of p, where no
// call site is. The thread edit replaces `std::thread` (11 bytes) with `crate::rt` (9), so the later columns of that line
// move by -2 and the returned map is what takes them back to the committed source.
func Rust(src []byte) ([]byte, *Map, error) {
	var edits []Edit
	for i, l := range strings.Split(string(src), "\n") {
		if tm := threadRust.FindAllStringIndex(l, -1); len(tm) > 0 {
			for _, m := range tm {
				edits = append(edits, Edit{i + 1, m[0], len("std::thread"), "crate::rt"})
			}
			if strings.Count(l, "thread::") != len(tm) {
				return nil, nil, fmt.Errorf("fixture.rs:%d: only `std::thread::spawn(` and `std::thread::scope(` can be wrapped: %q", i+1, l)
			}
		} else if strings.Contains(l, "thread::") {
			return nil, nil, fmt.Errorf("fixture.rs:%d: only `std::thread::spawn(` and `std::thread::scope(` can be wrapped: %q", i+1, l)
		}
		if m := probeRust.FindStringSubmatchIndex(l); m != nil {
			edits = append(edits, Edit{i + 1, m[2], 0, ".guard()"})
		} else if strings.Contains(l, "let _a = p(") {
			return nil, nil, fmt.Errorf("fixture.rs:%d: the probe must be `let _a = p(\"<id>\");` on a line of its own: %q", i+1, l)
		}
	}
	return Apply(src, edits)
}
