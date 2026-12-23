// Package hiddenunicode guards the repository against invisible characters (Renovate warns
// about them). Nothing is allowed: write a visible placeholder and substitute it in the test.
package hiddenunicode

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// bad returns why r is not allowed, or "".
func bad(r rune) string {
	switch {
	case r == '\t' || r == '\n' || r == '\r' || r == ' ':
		return ""
	case r < 0x20 || r == 0x7f:
		return "control character"
	case unicode.Is(unicode.Cf, r):
		return "format character (Cf)"
	case unicode.Is(unicode.Co, r):
		return "private use character (Co)"
	case unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r):
		return "line or paragraph separator"
	case unicode.Is(unicode.Zs, r):
		return "space separator other than U+0020"
	case unicode.Is(unicode.Variation_Selector, r):
		return "variation selector"
	case r > 0x7f && !unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Cs):
		return "unassigned or unknown character (Cn)"
	}
	return ""
}

// scan returns "line: reason" problems of one text file.
func scan(b []byte) []string {
	if !utf8.Valid(b) {
		return nil
	}
	var out []string
	if bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) {
		out = append(out, "1: byte order mark")
	}
	line := 1
	for i, r := range string(b) {
		if r == '\n' {
			line++
			continue
		}
		if i == 0 && r == 0xfeff {
			continue
		}
		if why := bad(r); why != "" {
			out = append(out, fmt.Sprintf("%d: U+%04X %s", line, r, why))
		}
	}
	return out
}

func TestScan(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"plain\ttext\r\n→ é 日本\n", 0},
		{"a\u0000b", 1},
		{"\ufeffx", 1},
		{"a\u0000b\nc\u0000", 2},
		{"x\x01", 1},
		{"a\ufe0f", 1},
		{"a\ue000", 1},
		{"a\u0000", 1},
		{"a\u00a0b", 1},          // Zs: no-break space
		{"a\u200bb\nc\u2028", 2}, // Cf: zero width space; Zl: line separator
		{"a\u0378", 1},           // Cn: unassigned
	} {
		if got := scan([]byte(c.in)); len(got) != c.want {
			t.Errorf("%q: got %v, want %d problems", c.in, got, c.want)
		}
	}
}

func TestNoHiddenUnicode(t *testing.T) {
	out, err := exec.Command("git", "-C", "../..", "ls-files", "-z").Output()
	if err != nil {
		testtool.Unavailable(t, "git ls-files: %v", err)
	}
	read := 0
	for _, name := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		b, err := os.ReadFile("../../" + name)
		if err != nil {
			continue // deleted in the work tree, or a submodule
		}
		read++
		for _, p := range scan(b) {
			t.Errorf("%s:%s", name, p)
		}
	}
	if read < 100 {
		t.Errorf("read only %d files: the guard scans nothing", read)
	}
}
