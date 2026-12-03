package gen

import (
	_ "embed"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

//go:embed driver_dart.tmpl
var driverDart []byte

const dartFile = "fixture.dart"

// probe is the template function {{probe "T.m" "m"}}. It stands alone on the first line
// of a function body; the generator replaces it (same line, nothing else moves) by
// p('fixture.dart:<line>:<col> T.m'), where line:col is the first whole-word occurrence of
// the search token (the last dot-separated part of the name when none is given) on the
// line above, which must end with "{".
func probe(name string, token ...string) string {
	t := name[strings.LastIndex(name, ".")+1:]
	if len(token) > 0 {
		t = token[0]
	}
	return "@@PROBE " + name + "|" + t + "@@"
}

var probeRe = regexp.MustCompile(`^(\s*)@@PROBE (.*)\|(.*)@@$`)

func isIdent(b byte) bool {
	return b == '_' || b == '$' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
}

// findWord returns the byte index of the first occurrence of tok that is not part of a longer identifier.
func findWord(line, tok string) int {
	for from := 0; from <= len(line)-len(tok); {
		i := strings.Index(line[from:], tok)
		if i < 0 {
			return -1
		}
		i += from
		before := i == 0 || !isIdent(line[i-1]) || !isIdent(tok[0])
		after := i+len(tok) == len(line) || !isIdent(line[i+len(tok)]) || !isIdent(tok[len(tok)-1])
		if before && after {
			return i
		}
		from = i + 1
	}
	return -1
}

var (
	ctrlRe = regexp.MustCompile(`^(?:\}\s*)?(?:else\s+)?(?:if|for|while|switch|catch|on|else|do|try|finally)\b`)
	declRe = regexp.MustCompile(`^(?:[\w<>?,.\[\] ]+\s+)?(?:[\w.$]+\s*\([^()]*\)\s*(?:async\*?|sync\*)?|get\s+[\w$]+)\s*\{$`)
)

// FillProbes replaces every probe placeholder line. It also fails on a line that looks
// like a named function declaration ending in "{" and is not followed by a placeholder.
func FillProbes(src []byte) ([]byte, []string) {
	lines := strings.Split(string(src), "\n")
	var errs []string
	bad := func(i int, f string, a ...any) {
		errs = append(errs, fmt.Sprintf("%s:%d: %s", dartFile, i+1, fmt.Sprintf(f, a...)))
	}
	for i, l := range lines {
		tl := strings.TrimSpace(l)
		m := probeRe.FindStringSubmatch(l)
		if m == nil {
			if strings.Contains(l, "@@PROBE") {
				bad(i, "a probe must stand alone on its line")
			} else if declRe.MatchString(tl) && !ctrlRe.MatchString(tl) && !strings.Contains(lineAt(lines, i+1), "@@PROBE") {
				bad(i, "function declaration without a probe on the next line")
			}
			continue
		}
		name, tok := m[2], m[3]
		if i == 0 || !strings.HasSuffix(strings.TrimRight(lines[i-1], " \t\r"), "{") {
			bad(i, "the line above the probe of %s must be a declaration ending with {", name)
			continue
		}
		if strings.ContainsAny(name, "'\\$\n") || name == "" || tok == "" {
			bad(i, "bad probe name %q", name)
			continue
		}
		decl := lines[i-1]
		if k := findWord(decl, tok); k < 0 {
			bad(i, "%q not found on the declaration line above: %q", tok, strings.TrimSpace(decl))
		} else if strings.ContainsFunc(decl, func(r rune) bool { return r > 127 }) {
			bad(i, "the declaration line must be ASCII (columns are counted in bytes)")
		} else {
			lines[i] = fmt.Sprintf("%sp('%s:%d:%d %s');", m[1], dartFile, i, k+1, name)
		}
	}
	return []byte(strings.Join(lines, "\n")), errs
}

func lineAt(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return ""
}

var (
	strRe     = regexp.MustCompile(`'(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"`)
	dRe       = regexp.MustCompile(`\bd\(\)`)
	tRe       = regexp.MustCompile(`\bt\(`)
	callRe    = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*(?:<[^<>()]*>)?\(`)
	notACall  = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "catch": true, "assert": true, "d": true, "t": true, "p": true}
	lineCmtRe = regexp.MustCompile(`//.*$`)
)

// code returns a line without string literals and the // comment.
func code(l string) string { return lineCmtRe.ReplaceAllString(strRe.ReplaceAllString(l, "''"), "") }

// CheckDart returns the textual problems of a rendered Dart template: more than MaxD
// d() sites (loops are not multiplied: the text has no loop structure) and more than one
// call-looking token on a line besides t/d/p, if/for/while/switch/catch and assert.
func CheckDart(src []byte) []string {
	var errs []string
	d := 0
	for i, l := range strings.Split(string(src), "\n") {
		l = code(l)
		d += len(dRe.FindAllString(l, -1))
		n := 0
		for _, m := range callRe.FindAllStringSubmatch(l, -1) {
			if !notACall[m[1]] {
				n++
			}
		}
		if n > 1 {
			errs = append(errs, fmt.Sprintf("%s:%d: %d call expressions on one line (at most one besides t/d/p)", dartFile, i+1, n))
		}
	}
	if d > MaxD {
		errs = append(errs, fmt.Sprintf("%s: %d d() call sites (limit %d)", dartFile, d, MaxD))
	}
	sort.Strings(errs)
	return errs
}

func buildDart(src []byte) (map[string][]byte, []string) {
	problems := CheckDart(src)
	probed, perrs := FillProbes(src)
	return map[string][]byte{dartFile: probed, "main.dart": driverDart}, append(problems, perrs...)
}

// CountDart returns the static number of d() sites and t() marks of a Dart fixture.
func CountDart(src []byte) (d, t int, err error) {
	for _, l := range strings.Split(string(src), "\n") {
		l = code(l)
		d += len(dRe.FindAllString(l, -1))
		t += len(tRe.FindAllString(l, -1))
	}
	return d, t, nil
}
