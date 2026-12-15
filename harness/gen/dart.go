package gen

import (
	"bytes"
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
// p('fixture.dart:<line>:<col> T.m');, where line:col is the first whole-word occurrence of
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

// eprobe is the template function {{eprobe "name" "token"}} for a function whose body is an
// expression (`=>`), which has no statement position for a probe. It stands in the
// expression, as the first element of a record: `=> ({{eprobe "f" "f"}}, x + 1).$2`.
// The generator replaces the record by `x + 1` and marks the line (see ExprMark). The
// probe's position line:col is that of the first whole-word occurrence of the token
// before it on the same line. A line holds at most one expression probe.
func eprobe(name string, token ...string) string {
	t := name[strings.LastIndex(name, ".")+1:]
	if len(token) > 0 {
		t = token[0]
	}
	return "@@EPROBE " + name + "|" + t + "@@"
}

var eprobeRe = regexp.MustCompile(`@@EPROBE ([^|@]*)\|([^@]*)@@`)

// eprobeStartRe is the start of the record of an expression probe: `(@@EPROBE ...@@, `.
var eprobeStartRe = regexp.MustCompile(`\(@@EPROBE ([^|@]*)\|([^@]*)@@, `)

// eprobeRec finds the record `(@@EPROBE ...@@, <expr>).$2` of an expression probe. It
// returns the indexes [start, end, exprStart, exprEnd) of the record (with its `.$2`) and
// of <expr>, where the record's own closing parenthesis is found by counting parentheses
// from its start, ignoring strings. nil if there is none.
func eprobeRec(l string) []int {
	loc := eprobeStartRe.FindStringIndex(l)
	if loc == nil {
		return nil
	}
	depth := 0
	for k := loc[0]; k < len(l); k++ {
		switch c := l[k]; c {
		case '\'', '"':
			for k++; k < len(l) && l[k] != c; k++ {
				if l[k] == '\\' {
					k++
				}
			}
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				if !strings.HasPrefix(l[k+1:], ".$2") {
					return nil
				}
				return []int{loc[0], k + 4, loc[1], k}
			}
		}
	}
	return nil
}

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

// DartSDK is the SDK constraint of fixtures/dart/pubspec.yaml, which pins the Dart language version (§0.1).
const DartSDK = "^3.14.0"

const dartPubspec = "name: rivus_bench_dart_fixtures\ndescription: Generated Dart fixtures of rivus-bench. They use only the SDK and the runtime package.\npublish_to: none\n\nenvironment:\n  sdk: " + DartSDK + "\n\ndependencies:\n  rivus_bench_rt:\n    path: ../../harness/rt/dart\n"

var (
	ctrlRe = regexp.MustCompile(`^(?:\}\s*)?(?:[A-Za-z_]\w*\s*:\s*)?(?:else\s+)?(?:if|for|await\s+for|while|switch|catch|on|else|do|try|finally)\b`)
	// classRe matches a class header, whose primary constructor's parameters `class P(final int x) {` are not a
	// function body: the constructor's body is the `this : ... {` member.
	classRe = regexp.MustCompile(`^(?:(?:abstract|base|final|interface|sealed|mixin|const)\s+)*class\s`)
	// switchRe matches a line that opens the body of a switch, as a statement or an expression
	// (`final v = switch (o) {`, `return switch (o) {`).
	switchRe = regexp.MustCompile(`\bswitch\s*\(.*\)\s*\{$`)
	// switchStmtRe matches a line that starts with a switch statement (maybe after `}` and a label).
	switchStmtRe = regexp.MustCompile(`^(?:[A-Za-z_]\w*\s*:\s*)?switch\b`)
	declRe       = regexp.MustCompile(`^(?:[\w<>?,.\[\] ]+\s+)?(?:[\w.$]+\s*\([^()]*\)\s*(?:async\*?|sync\*)?|get\s+[\w$]+)\s*\{$`)
	// fnRe matches the end of a function-like body opener that declRe does not: a closure
	// `(a, b) {`, `x.sort((a, b) {`, `(a) async {`, a constructor `A() : x = 1 {` or the last
	// line of a parameter list `) {`.
	fnRe = regexp.MustCompile(`\)\s*(?::[^{]*)?(?:async\*?|sync\*)?\s*\{$`)
	// arrowRe matches a function whose body is an expression: `(…) =>`, `(…) async =>`, `get x =>`.
	arrowRe = regexp.MustCompile(`\)\s*(?:async\s*)?=>|\bget\s+[\w$]+\s*=>`)
)

// FillProbes replaces every probe placeholder line. It fails on a function-like line
// (named function, method, getter, constructor, closure) ending in "{" that is not followed
// by a placeholder, and on every function written with "=>" that has no expression probe
// (eprobe): an expression body has no statement position for a probe.
func FillProbes(src []byte) ([]byte, []string) { return FillProbesFile(src, dartFile) }

// FillProbesFile is FillProbes for the file `file` (a path below the fixture's directory): the positions and callee ids it writes, and
// the problems it reports, name that file.
func FillProbesFile(src []byte, file string) ([]byte, []string) { return fillProbes(src, file, false) }

// FillProbesProgram is FillProbesFile for a file of a program (programs/dart): a function written with `=>` needs no
// expression probe there. The take finds it in the text and wraps it on its copy (harness/wrap, ScanDart); the fixtures keep
// the rule of FillProbesFile.
func FillProbesProgram(src []byte, file string) ([]byte, []string) {
	return fillProbes(src, file, true)
}

func fillProbes(src []byte, file string, program bool) ([]byte, []string) {
	lines := strings.Split(string(src), "\n")
	var errs []string
	bad := func(i int, f string, a ...any) {
		errs = append(errs, fmt.Sprintf("%s:%d: %s", file, i+1, fmt.Sprintf(f, a...)))
	}
	var exprSwitch []bool // one entry per open brace: is it the body of a switch expression?
	for i, l := range lines {
		tl := strings.TrimSpace(l)
		m := probeRe.FindStringSubmatch(l)
		cl := strings.TrimSpace(code(l))
		inSwitchExpr := len(exprSwitch) > 0 && exprSwitch[len(exprSwitch)-1] // its arms `pattern => value` are not functions
		for k := 0; k < len(cl); k++ {
			switch cl[k] {
			case '{':
				exprSwitch = append(exprSwitch, switchRe.MatchString(cl) && k == strings.LastIndex(cl, "{") && !switchStmtRe.MatchString(strings.TrimLeft(cl, "} ")))
			case '}':
				if len(exprSwitch) > 0 {
					exprSwitch = exprSwitch[:len(exprSwitch)-1]
				}
			}
		}
		if m == nil && strings.Count(l, "@@EPROBE") > 1 {
			bad(i, "more than one expression probe on a line (one ` // @p` marker per line): %q", tl)
			continue
		}
		if m == nil && strings.Contains(l, "@@EPROBE") {
			loc := eprobeRe.FindStringSubmatchIndex(l)
			if loc == nil || eprobeRec(l) == nil || !arrowRe.MatchString(cl) {
				bad(i, "bad expression probe: %q", tl)
				continue
			}
			name, tok := l[loc[2]:loc[3]], l[loc[4]:loc[5]]
			before := l[:loc[0]]
			if k := findWord(before, tok); k < 0 || strings.ContainsAny(name, "'\\$\n") || name == "" || tok == "" {
				bad(i, "%q not found before the expression probe of %q: %q", tok, name, tl)
			} else if strings.ContainsFunc(before, func(r rune) bool { return r > 127 }) {
				bad(i, "the line of an expression probe must be ASCII (columns are counted in bytes)")
			} else {
				rec := eprobeRec(l)
				expr := l[rec[2]:rec[3]]
				if lineCmtRe.MatchString(strRe.ReplaceAllString(l, "''")) {
					bad(i, "a line with an expression probe cannot carry a comment: %q", tl)
					continue
				}
				lines[i] = l[:rec[0]] + expr + l[rec[1]:] + fmt.Sprintf(" // @p %d-%d %s:%d:%d %s", rec[0], rec[0]+len(expr), file, i+1, k+1, name)
			}
			continue
		}
		if m == nil {
			if strings.Contains(l, "@@PROBE") {
				bad(i, "a probe must stand alone on its line")
			} else if arrowRe.MatchString(armBody(cl, inSwitchExpr)) && !program {
				bad(i, "function with an expression body (=>) without an expression probe ({{eprobe}}): %q", tl)
			} else if (declRe.MatchString(cl) || fnRe.MatchString(cl)) && !ctrlRe.MatchString(cl) && !switchRe.MatchString(cl) && !classRe.MatchString(cl) && !strings.Contains(lineAt(lines, i+1), "@@PROBE") {
				bad(i, "function, closure or constructor without a probe on the next line: %q", tl)
			}
			continue
		}
		name, tok := m[2], m[3]
		if i == 0 || !strings.HasSuffix(strings.TrimRight(lines[i-1], " \t\r"), "{") {
			bad(i, "the line above the probe of %s must be a declaration ending with {", name)
			continue
		}
		if strings.ContainsAny(name, "'\\\n") || name == "" || tok == "" {
			bad(i, "bad probe name %q", name)
			continue
		}
		// The declaration may span lines (a constructor with an initializer list, one
		// call per line): the header is the lines back to the one that ends a statement
		// or a block, and the token is the first whole word in it, the last line first.
		first := i - 1
		for first > 0 && !endsHeader(lines[first-1]) {
			first--
		}
		// a constructor's initializer list (everything after the header's top-level ":") is not the declaration:
		// its own calls (`super.other(`) may carry the token
		last, lastEnd := i-1, -1  // lastEnd: the part of lines[last] that is searched (-1: all of it)
		depth, prev := 0, byte(0) // prev: the last non-space byte seen
	scan:
		for j := first; j < i; j++ {
			cj := code(lines[j])
			for c := 0; c < len(cj); c++ {
				switch cj[c] {
				case '(', '[', '{':
					depth++
				case ')', ']', '}':
					depth--
				case ':':
					// the initializer colon follows the closed parameter list; a case label or a map key's
					// colon does not
					if depth == 0 && prev == ')' {
						last, lastEnd = j, c
						break scan
					}
				}
				if cj[c] != ' ' && cj[c] != '\t' {
					prev = cj[c]
				}
			}
		}
		at, k := -1, -1
		for j := last; j >= first && k < 0; j-- {
			text := lines[j]
			if j == last && lastEnd >= 0 {
				// search the code only (a token inside an earlier string literal is not the
				// parameter), then map the hit back to the raw line
				if k = findWord(code(text)[:lastEnd], tok); k >= 0 {
					k = rawOffset(text, k)
				}
			} else {
				k = findWord(text, tok)
			}
			if k >= 0 {
				at = j
			}
		}
		if k < 0 {
			bad(i, "%q not found on the declaration line above: %q", tok, strings.TrimSpace(lines[i-1]))
		} else if strings.ContainsFunc(lines[at], func(r rune) bool { return r > 127 }) {
			bad(i, "the declaration line must be ASCII (columns are counted in bytes)")
		} else {
			end := BodyEnd(lines, i)
			if end < 0 {
				bad(i, "the closing brace of %s must start its line", name)
				continue
			}
			// a `$` of the name (`_$CellFromJson`) is escaped: in a Dart string it starts an interpolation
			lines[i] = fmt.Sprintf("%sp('%s:%d:%d %s');", m[1], file, at+1, k+1, strings.ReplaceAll(name, "$", `\$`))
		}
	}
	return []byte(strings.Join(lines, "\n")), errs
}

// armBody is the part of a line a function's `=>` can be in: in the body of a switch
// expression the arm's own `=>` is not a function's, so the line up to it is cut off.
func armBody(cl string, inSwitchExpr bool) string {
	if !inSwitchExpr {
		return cl
	}
	if _, rest, ok := strings.Cut(cl, "=>"); ok {
		return rest
	}
	return cl
}

var caseRe = regexp.MustCompile(`^(?:case|default)\b`)

// rawOffset maps the offset c in code(l) to the offset in l: code() shrinks each string literal to ”.
func rawOffset(l string, c int) int {
	shift := 0
	for _, m := range strRe.FindAllStringIndex(l, -1) {
		start := m[0] - shift
		if c < start {
			break
		}
		if c < start+2 {
			return m[0]
		}
		shift += m[1] - m[0] - 2
	}
	return c + shift
}

// endsHeader reports whether the line ends a statement or a block, or is a `case`/`default` label (or is empty), so
// that the next line starts a declaration.
func endsHeader(l string) bool {
	c := strings.TrimSpace(code(l))
	return c == "" || caseRe.MatchString(c) || strings.HasSuffix(c, ";") || strings.HasSuffix(c, "{") || strings.HasSuffix(c, "}")
}

// BodyEnd (exported for the tests of the truth package) is the index of the line that closes the function body whose probe is on line
// i (the body opens at the end of the line above): the first line from i on where the
// braces balance, which must start with that brace. -1 if there is none.
func BodyEnd(lines []string, i int) int { return bodyEnd(lines, i, code) }

// bodyEnd is BodyEnd for a language whose code() is strip.
func bodyEnd(lines []string, i int, strip func(string) string) int {
	depth := 1
	for j := i; j < len(lines); j++ {
		c := strip(lines[j])
		for k := 0; k < len(c); k++ {
			switch c[k] {
			case '{':
				depth++
			case '}':
				if depth--; depth == 0 {
					if strings.HasPrefix(strings.TrimSpace(lines[j]), "}") {
						return j
					}
					return -1
				}
			}
		}
	}
	return -1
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
	callRe    = regexp.MustCompile(`([A-Za-z_$][\w$]*)\s*(?:<[^<>()]*>)?\(`)
	notACall  = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "catch": true, "assert": true, "d": true, "t": true, "p": true}
	lineCmtRe = regexp.MustCompile(`//.*$`)
)

// code returns a line without string literals and the // comment.
func code(l string) string { return lineCmtRe.ReplaceAllString(strRe.ReplaceAllString(l, "''"), "") }

// ExprMark is the end-of-line comment that marks the expression body of a line: the
// committed fixture keeps `=> <expr>` as the template wrote it and adds
// `// @p <from>-<to> <callee id>` after it, the byte offsets of <expr> in the line.
// harness/wrap turns the marked expression into `px(p('<id>'), () => <expr>)` at take-truth time.
var ExprMark = regexp.MustCompile(` // @p (\d+)-(\d+) (.*)$`)

// Code is code for the other packages: a line without strings and its // comment.
func Code(l string) string { return code(l) }

var (
	loopRe    = regexp.MustCompile(`^(?:[A-Za-z_]\w*\s*:\s*)?(?:await\s+for|for|while|do)\b`)
	doRe      = regexp.MustCompile(`^(?:[A-Za-z_]\w*\s*:\s*)?do\b`)
	doWhileRe = regexp.MustCompile(`^while\b.*;$`)
)

// braceMult is K^n for n loops.
func braceMult(loops int) int {
	m := 1
	for ; loops > 0; loops-- {
		m *= K
	}
	return m
}

// unsupportedRe matches what code() cannot strip: block comments, multi-line strings and a
// quote inside ${...}.
var unsupportedRe = regexp.MustCompile(`/\*|'''|"""|\$\{[^}]*['"]`)

// CheckDart returns the textual problems of a rendered Dart template: more than MaxD
// d() sites per run (each counted K times for every loop around it, like the Go checker;
// loop nesting is tracked by braces, so a loop body must be a block), and more than one
// call-looking token on a line besides t/d/p, if/for/while/switch/catch and assert.
func CheckDart(src []byte) []string {
	var errs []string
	d := 0
	var stack []byte // one entry per open brace: 'd' a do body, 'l' another loop body, 0 any other block
	loops := 0
	var wasDo bool
	pop := func() {
		if len(stack) == 0 {
			return
		}
		k := stack[len(stack)-1]
		wasDo = k == 'd'
		if k != 0 {
			loops--
		}
		stack = stack[:len(stack)-1]
	}
	for i, l := range strings.Split(string(src), "\n") {
		if bad := unsupportedRe.FindString(l); bad != "" {
			errs = append(errs, fmt.Sprintf("%s:%d: %q is not supported (the checks read a line's code with strings and // comments removed, nothing else)", dartFile, i+1, bad))
		}
		l = code(l)
		rest := strings.TrimSpace(l)
		wasDo = false
		for strings.HasPrefix(rest, "}") {
			pop()
			rest = strings.TrimSpace(rest[1:])
		}
		loop := loopRe.MatchString(rest)
		tail := wasDo && doWhileRe.MatchString(rest) // `} while (d());` closes a do-while, its condition runs once per iteration
		if loop && !tail && !strings.Contains(rest, "{") {
			errs = append(errs, fmt.Sprintf("%s:%d: a loop body must be a block ({ on the loop line)", dartFile, i+1))
		}
		mult := braceMult(loops)
		if (loop && !tail) || tail {
			mult *= K
		}
		d += mult * len(dRe.FindAllString(l, -1))
		lastOpen := strings.LastIndex(rest, "{")
		for k := 0; k < len(rest); k++ {
			switch rest[k] {
			case '{':
				var kind byte
				if loop && !tail && k == lastOpen && strings.HasSuffix(rest, "{") {
					kind = 'l'
					if doRe.MatchString(rest) {
						kind = 'd'
					}
					loops++
				}
				stack = append(stack, kind)
			case '}':
				pop()
			}
		}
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
		errs = append(errs, fmt.Sprintf("%s: %d d() calls per run counting loops %d times (limit %d)", dartFile, d, K, MaxD))
	}
	sort.Strings(errs)
	return errs
}

func buildDart(src []byte, variants []string) (map[string][]byte, []string) {
	problems := CheckDart(src)
	full := string(src)
	for _, v := range variants {
		// each variant is checked alone: the d() limit of §2.1 counts one run, and a run reaches one variant
		name := variantName(v)
		for _, p := range CheckDart([]byte(v)) {
			problems = append(problems, name+": "+p)
		}
		if d, _, _ := CountDart([]byte(v)); d > MaxDVariant {
			problems = append(problems, fmt.Sprintf("%s: %d d() sites (limit %d per variant)", name, d, MaxDVariant))
		}
	}
	if len(variants) > 0 {
		full += "\n" + FlowMarker + "\n\n" + strings.Join(variants, "\n")
	}
	driver := driverDart
	if len(variants) > 0 {
		// the driver reaches the variants through this map (§4: the table is checked by running)
		var names []string
		for _, v := range variants {
			n := variantName(v)
			names = append(names, "'"+n+"': "+n)
		}
		full += "\nfinal Map<String, dynamic Function()> flowVariants = {" + strings.Join(names, ", ") + "};\n"
		driver = bytes.Replace(driver, []byte("runDriver(args, fixture)"), []byte("runDriver(args, fixture, flows: flowVariants)"), 1)
	}
	probed, perrs := FillProbes([]byte(full))
	perrs = append(perrs, Wrapped(probed)...)
	return map[string][]byte{dartFile: probed, "main.dart": driver}, append(problems, perrs...)
}

// wrapperRe matches what harness/wrap adds to a Dart copy: the activation and the end hooks.
var wrapperRe = regexp.MustCompile(`\bfinal \$a\b|\bpe\(|\bpx\(`)

// Wrapped returns an error for each line of a generated Dart fixture that holds the
// end-recording wrapper, which only take-truth adds, to a copy (§2.4).
func Wrapped(src []byte) []string {
	var errs []string
	for i, l := range strings.Split(string(src), "\n") {
		if wrapperRe.MatchString(code(l)) {
			errs = append(errs, fmt.Sprintf("%s:%d: the end-recording wrapper is not part of a committed fixture", dartFile, i+1))
		}
	}
	return errs
}

// CountDart returns the static number of d() sites and t() marks of a Dart fixture.
func CountDart(src []byte) (d, t int, err error) {
	text, _, _ := strings.Cut(string(src), FlowMarker) // the variants are not part of the row's run
	for _, l := range strings.Split(text, "\n") {
		l = code(l)
		d += len(dRe.FindAllString(l, -1))
		t += len(tRe.FindAllString(l, -1))
	}
	return d, t, nil
}
