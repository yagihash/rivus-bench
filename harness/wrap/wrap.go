// Package wrap adds the end-recording wrapper (§2.4) to a copy of a fixture and maps
// positions of the copy back to the committed fixture.
//
// The committed fixtures stay wrapper-free, so the syntax tools analyze is the syntax of
// the template. take-truth wraps a copy in a temporary directory, runs that, and writes
// positions of the committed fixture in the truth. The wrapper changes no line count; it
// only inserts text (or replaces a marker) inside lines, so a position moves by the
// characters added before it on its line.
package wrap

import (
	"fmt"
	"sort"
	"strings"
)

// Edit replaces Del bytes at byte offset Off of line Line (1-based) of the committed
// source with Text.
type Edit struct {
	Line, Off, Del int
	Text           string
}

// Map maps columns of the wrapped source back to the committed one.
type Map struct{ byLine map[int][]Edit }

// Apply applies the edits and returns the wrapped source and the map back. An edit must
// not contain a newline and edits of one line must not overlap.
func Apply(src []byte, edits []Edit) ([]byte, *Map, error) {
	lines := strings.Split(string(src), "\n")
	m := &Map{map[int][]Edit{}}
	for _, e := range edits {
		if e.Line < 1 || e.Line > len(lines) || e.Off < 0 || e.Del < 0 || e.Off+e.Del > len(lines[e.Line-1]) || strings.Contains(e.Text, "\n") {
			return nil, nil, fmt.Errorf("fixture.go:%d: bad wrapper edit at %d", e.Line, e.Off)
		}
		m.byLine[e.Line] = append(m.byLine[e.Line], e)
	}
	for n, es := range m.byLine {
		sort.SliceStable(es, func(i, j int) bool { return es[i].Off < es[j].Off })
		l, out, last := lines[n-1], &strings.Builder{}, 0
		for _, e := range es {
			if e.Off < last {
				return nil, nil, fmt.Errorf("fixture.go:%d: overlapping wrapper edits", n)
			}
			out.WriteString(l[last:e.Off])
			out.WriteString(e.Text)
			last = e.Off + e.Del
		}
		out.WriteString(l[last:])
		lines[n-1] = out.String()
	}
	return []byte(strings.Join(lines, "\n")), m, nil
}

// Back maps a 1-based column of a line of the wrapped source to the committed source. A
// position inside text the wrapper added has no place there and is an error; the start of text
// that replaced something is the start of what it replaced.
func (m *Map) Back(line, col int) (int, error) {
	if m == nil || col < 1 {
		return col, nil
	}
	w, delta := col-1, 0 // byte offsets
	for _, e := range m.byLine[line] {
		from := e.Off + delta // where the edit's text starts in the wrapped line
		if w < from {
			break
		}
		if w == from && e.Del > 0 { // the first byte of replaced text is the first byte of what it replaced
			break
		}
		if w < from+len(e.Text) {
			return 0, fmt.Errorf("fixture.go:%d:%d: position inside the wrapper's text", line, col)
		}
		delta += len(e.Text) - e.Del
	}
	return w - delta + 1, nil
}
