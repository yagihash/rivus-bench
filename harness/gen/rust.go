package gen

import (
	_ "embed"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

//go:embed driver_rust.tmpl
var driverRust []byte

const rustFile = "fixture.rs"

// How a Rust fixture is generated. `harness generate -lang rust` renders templates/rust/*.tmpl for the rows in state `template` into
// fixtures/rust/<fixture-id>/: Cargo.toml, main.rs (the driver) and fixture.rs (the template's code with the probes). It follows the shape of
// Dart's generator, where it differs:
//
//   - A Cargo package per fixture, not one workspace. The package has no dependency (std only; a template can bring path crates, see
//     harness/truth/rust.go), edition 2024 (RustEdition) and the profile the call probe needs: opt-level = 0, debug = 1 (line tables are
//     enough), panic = "unwind", incremental = false. Overflow checks: the profile does not set overflow-checks, so the dev default holds: on
//     (see RustOverflowChecks below and "_meta.json" in harness/truth/rust.go). Why not a workspace with a crate per fixture: take-truth builds a
//     copy with the wrapped fixture.rs, so a workspace would be copied and rebuilt as a whole for each fixture, or all the copies would be
//     built by one `cargo build` that stops at the first failing fixture and puts every build behind one lock on the target directory. A
//     package of its own is built in parallel with the others (one target directory each), its failure names its fixture, and a workspace
//     would not save a compilation: rt.rs is a module of each fixture's crate (`#[path = "../../../harness/rt/rust/src/rt.rs"] mod rt;`,
//     so there is no copy of it in fixtures/) and is compiled once per fixture either way.
//   - Probes. A template writes `{{probe "name" "token"}}` alone on the first line of a function body, as for Dart; the generator turns it
//     into `let _a = p("fixture.rs:<line>:<col> <name>");`, where the position is the first whole-word `token` of the declaration above (the
//     closure's opening `|` for a closure). The committed fixture has no `.guard()`: harness/wrap adds it on the copy. The generator fails
//     on a function or closure with a block body that has no probe (except a `const fn`, whose body cannot call p: it has none, so a fixture
//     must not call one at run time, where the call would be missing from the truth; it uses it in a constant, whose compile-time evaluation
//     is not a call), and on a closure whose body is an expression (it has no statement for a probe; write a block). Marks and decisions
//     are t(n) and d() of rt.rs.
//   - Checks on the template (CheckRust), as for Dart and Go: at most 6 d() per run with each loop counted twice, at most one call on a line
//     besides t/d/p, a loop body is a block, and a line is read with its strings, chars and `//` comment removed; block comments, raw
//     strings with `#` (a raw string without `#`, r"...", is read: it has no escapes) and a string over several lines are not understood
//     and fail.

// RustEdition is the edition of every fixture's Cargo.toml: the language version of the Rust
// fixtures.
const RustEdition = "2024"

// rustCrateDirs are the directories of the crates that a fixture can bring, with the files of each given in the template (`//file: pm/Cargo.toml`,
// `//file: pm/src/lib.rs`, as the packages of a Go fixture): `pm` is the crate of a procedural macro (`proc-macro = true`: a procedural macro has to be
// a crate of its own) and `ext` is a library crate with a `macro_rules!` that the fixture uses (a macro of another crate). Each is a package of its own
// in the fixture directory that the fixture depends on by path, and uses only the toolchain: no registry, no third party.
var rustCrateDirs = []string{"ext", "pm"}

// RustOverflowChecks says whether the fixtures are built with overflow checks, read from the
// [profile.dev] that cargoToml writes (not a constant of its own): cargo's default for the dev
// profile is on, and an `overflow-checks = false` there turns it off. The CFG truth of the rows
// whose arithmetic overflows depends on it.
func RustOverflowChecks() bool {
	prof := false
	on := true
	for _, l := range strings.Split(string(cargoToml("x", nil)), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			prof = l == "[profile.dev]"
		} else if v, ok := strings.CutPrefix(l, "overflow-checks"); ok && prof {
			on = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(v), "=")) != "false"
		}
	}
	return on
}

// cargoToml is the Cargo.toml of one fixture: a package of its own, with the crates it brings (rustCrateDirs) as its dependencies: crates are the
// directories of the fixture that have a Cargo.toml. The
// profile is the one the call probe needs (debug build, line tables, no inlining, unwinding
// panics, see the header of harness/rt/rust/src/rt.rs); incremental builds are off because every build is a clean one.
func cargoToml(id string, crates []string) []byte {
	var lines []string
	for _, c := range crates {
		lines = append(lines, c+" = { path = \""+c+"\" }")
	}
	return CargoToml("generate", id, lines)
}

// CargoToml is cargoToml with the command named in the header (`harness <cmd>`) and the lines of [dependencies] given as they are (`name = { path = "..." }`), for the generators of other
// packages that write the same manifest (harness/axes, harness/combos) and add dependencies of their own.
func CargoToml(cmd, id string, depLines []string) []byte {
	deps := ""
	if len(depLines) > 0 {
		deps = "\n[dependencies]\n" + strings.Join(depLines, "\n") + "\n"
	}
	return []byte(`# Code generated by harness ` + cmd + `; DO NOT EDIT.
[package]
name = "` + id + `"
version = "0.0.0"
edition = "` + RustEdition + `"
publish = false

[[bin]]
name = "` + id + `"
path = "main.rs"
` + deps + `
[profile.dev]
opt-level = 0
debug = 1
incremental = false
panic = "unwind"
`)
}

// codeRust returns a line of Rust without the text of string and char literals (the quotes stay)
// and without the // comment. A lifetime or loop label (`'a`) is not a char literal and stays.
// A raw string without `#` (`r"a\n"`, `br"..."`, `cr"..."`) has no escapes and ends at the next quote. Block comments,
// raw strings with `#` and strings that continue on the next line are not understood: unsupportedRust finds them first.
func codeRust(l string) string {
	var b strings.Builder
	for i := 0; i < len(l); i++ {
		switch c := l[i]; {
		case c == '/' && i+1 < len(l) && l[i+1] == '/':
			return b.String()
		case c == '"':
			raw := rawRustStart(l, i)
			b.WriteByte('"')
			for i++; i < len(l) && l[i] != '"'; i++ {
				if l[i] == '\\' && !raw {
					i++
				}
			}
			b.WriteByte('"')
		case c == '\'' && i+2 < len(l) && l[i+1] != '\\' && l[i+2] == '\'':
			b.WriteString("''")
			i += 2
		case c == '\'' && i+1 < len(l) && l[i+1] == '\\':
			if j := strings.IndexByte(l[i+2:], '\''); j >= 0 {
				b.WriteString("''")
				i += 2 + j
				continue
			}
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// rawRustStart tells whether the quote at l[i] opens a raw string: it follows `r`, `br` or `cr` that is no end of a longer word.
func rawRustStart(l string, i int) bool {
	j := i - 1
	if j < 0 || l[j] != 'r' {
		return false
	}
	if j--; j >= 0 && (l[j] == 'b' || l[j] == 'c') {
		j--
	}
	return j < 0 || !(l[j] == '_' || l[j] >= 'a' && l[j] <= 'z' || l[j] >= 'A' && l[j] <= 'Z' || l[j] >= '0' && l[j] <= '9')
}

// isArmBarRust tells whether the `|` that closureExprRe found on the line opens a pattern with a leading bar and no closure. A `=>` or an
// `if` guard before the bar means the `|x|` is in an arm's guard or body, where it is a closure (`Some(v) if v.any(|x| x > 0) => 1`).
// The text in front of the bar is read back to the arm's start: the lines above (above, nearest last) up to the one that holds the previous
// arm's `=>` (the text after it counts), or that ends a block (`{`, `}`, `},`), so that a guard on a line above is seen (TestIsArmBarRust pins this).
func isArmBarRust(above []string, cl string) bool {
	loc := armBarRustRe.FindStringIndex(cl)
	if loc == nil {
		return false
	}
	pre := cl[:loc[0]]
	for i := len(above) - 1; i >= 0; i-- {
		a := strings.TrimSpace(codeRust(above[i]))
		if k := strings.LastIndex(a, "=>"); k >= 0 {
			pre = a[k+2:] + " " + pre
			break
		}
		if strings.HasSuffix(a, "{") || strings.HasSuffix(a, "}") || strings.HasSuffix(a, "},") || a == "" {
			break
		}
		pre = a + " " + pre
	}
	return !strings.Contains(pre, "=>") && !ifWordRustRe.MatchString(pre)
}

// CodeRust is codeRust for the other packages.
func CodeRust(l string) string { return codeRust(l) }

var (
	// unsupportedRust matches what codeRust cannot strip: block comments and raw strings with `#`.
	unsupportedRust = regexp.MustCompile(`/\*|\b[bc]?r#+"`)
	dRustRe         = regexp.MustCompile(`\bd\(\)`)
	tRustRe         = regexp.MustCompile(`\bt\(`)
	callRustRe      = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*(?:::<[^<>()]*>)?!?\s*\(`)
	notACallRust    = map[string]bool{"all": true, "any": true, "not": true, "if": true, "for": true, "while": true, "match": true, "loop": true, "return": true, "fn": true, "d": true, "t": true, "p": true, "source": true, "sink": true, "source_string": true, "sink_string": true}
	// stdWrapRustRe is a call that no fixture function can be: `Box::new(` allocates and `AssertUnwindSafe(` is a tuple-struct constructor. Neither is
	// a call site of the truth, so the one-call-per-line check reads `catch_unwind(AssertUnwindSafe(|| {` and `resume_unwind(Box::new(0u8))` as one call each.
	stdWrapRustRe = regexp.MustCompile(`\b(?:Box::new|AssertUnwindSafe)\s*\(`)
	loopRustRe    = regexp.MustCompile(`^(?:let\s+[^=]+=\s*)?(?:'\w+\s*:\s*)?(?:for|while|loop)\b`)
	fnRustRe      = regexp.MustCompile(`\bfn\s+\$?\w+`)
	// constFnRe is a `const fn`: its body cannot call the probe (`p` is not `const`), so it has none.
	constFnRe = regexp.MustCompile(`\bconst\s+(?:unsafe\s+)?(?:extern\s+"[^"]*"\s+)?fn\s+\w+`)
	// fnEndRe is the last line of a function header that spans lines: `) -> T {`.
	fnEndRe = regexp.MustCompile(`^\)\s*(?:->[^{]*)?\{$`)
	// closureBlockRe is a closure with a block body, `|a, b| {` or `move || {`; closureExprRe one with an expression body, which has no statement for the probe. A closure with a return type always has a block body, so `-> T {` is not one.
	closureBlockRe = regexp.MustCompile(`(?:^|[(,=]\s*|\bmove\s+)\|[^|]*\|\s*(?:->\s*[^{]+)?\{$`)
	closureExprRe  = regexp.MustCompile(`(?:[(,=]\s*|\bmove\s+)\|[^|]*\|\s*[^\s{>-]`)
	// armBarRustRe is a pattern with a leading `|` in brackets that a `=>` follows (`Some(| A | B) => x`), with only pattern tokens between
	// the bars and the `=>`. isArmBarRust adds that nothing before it on the line is a guard or an earlier arm.
	armBarRustRe = regexp.MustCompile(`[(,]\s*\|[\w\s:|(),&]*=>`)
	ifWordRustRe = regexp.MustCompile(`\bif\b`)
	probeRustRe  = regexp.MustCompile(`^(\s*)@@PROBE ([^|]*)\|(.*)@@$`)
	guardRe      = regexp.MustCompile(`\.guard\(\)`)
	// patHeadRe is the pattern of an `if let` / `while let`, or of a `let` that a chain continues with (`&& let`): `Some(x)` there is no call.
	patHeadRe = regexp.MustCompile(`(\b(?:if|while)|&&) let .*? = `)
)

// endsHeaderRust reports whether the line ends a statement or a block (or is empty), so that the next line starts a declaration.
func endsHeaderRust(l string) bool {
	c := strings.TrimSpace(codeRust(l))
	return c == "" || strings.HasSuffix(c, ";") || strings.HasSuffix(c, "{") || strings.HasSuffix(c, "}")
}

// FillProbesRust replaces every probe placeholder line (the template function {{probe "name" "token"}}) by
// `let _a = p("fixture.rs:<line>:<col> <name>");`, where line:col is the first whole-word occurrence of
// the token (the part after the last "." of the name when none is given) in the declaration above the
// placeholder, which must end with "{". The text stays on the placeholder's line, so no line moves.
// `let _a` is the activation: harness/wrap adds `.guard()` on the copy take-truth runs (§2.4).
// It fails on a function or closure with a block body that has no probe (a `const fn` has none: its body cannot call `p`), and on a closure
// whose body is an expression: it has no statement for the probe.
func FillProbesRust(src []byte) ([]byte, []string) { return fillProbesRust(src, false) }

// FillProbesRustProgram is FillProbesRust for a file of a program (programs/rust): a closure with an expression body needs no probe
// line there. The take finds it in the text and wraps it on its copy (harness/wrap, ScanRust); the fixtures keep the rule of FillProbesRust.
func FillProbesRustProgram(src []byte) ([]byte, []string) { return fillProbesRust(src, true) }

func fillProbesRust(src []byte, program bool) ([]byte, []string) {
	lines := strings.Split(string(src), "\n")
	var errs []string
	bad := func(i int, f string, a ...any) {
		errs = append(errs, fmt.Sprintf("%s:%d: %s", rustFile, i+1, fmt.Sprintf(f, a...)))
	}
	for i, l := range lines {
		cl := strings.TrimSpace(codeRust(l))
		m := probeRustRe.FindStringSubmatch(l)
		if m == nil {
			switch {
			case strings.Contains(l, "@@PROBE"):
				bad(i, "a probe must stand alone on its line")
			case closureExprRe.MatchString(cl) && !isArmBarRust(lines[:i], cl) && !strings.HasPrefix(cl, "fn ") && !program:
				bad(i, "closure with an expression body: write a block so that it can have a probe: %q", cl)
			case (fnRustRe.MatchString(cl) || fnEndRe.MatchString(cl) || closureBlockRe.MatchString(cl)) && strings.HasSuffix(cl, "{") && !strings.Contains(lineAt(lines, i+1), "@@PROBE") && !constFnRe.MatchString(cl):
				bad(i, "function or closure without a probe on the next line: %q", cl)
			}
			continue
		}
		name, tok := m[2], m[3]
		if i == 0 || !strings.HasSuffix(strings.TrimSpace(codeRust(lines[i-1])), "{") {
			bad(i, "the line above the probe of %s must be a declaration ending with {", name)
			continue
		}
		if strings.ContainsAny(name, "\"\\\n") || name == "" || tok == "" {
			bad(i, "bad probe name %q", name)
			continue
		}
		first := i - 1
		for first > 0 && !endsHeaderRust(lines[first-1]) {
			first--
		}
		at, k := -1, -1
		for j := i - 1; j >= first && k < 0; j-- {
			if k = findWord(codeRust(lines[j]), tok); k >= 0 {
				at = j
			}
		}
		switch {
		case k < 0:
			bad(i, "%q not found on the declaration line above: %q", tok, strings.TrimSpace(lines[i-1]))
		case strings.ContainsFunc(lines[at], func(r rune) bool { return r > 127 }):
			bad(i, "the declaration line must be ASCII (columns are counted in bytes)")
		case codeRust(lines[at])[:k] != lines[at][:k]:
			bad(i, "a string or comment in front of %q on the declaration line", tok)
		case bodyEnd(lines, i, codeRust) < 0:
			bad(i, "the closing brace of %s must start its line", name)
		default:
			lines[i] = fmt.Sprintf("%slet _a = p(%q);", m[1], fmt.Sprintf("%s:%d:%d %s", rustFile, at+1, k+1, name))
		}
	}
	return []byte(strings.Join(lines, "\n")), errs
}

// CheckRust returns the textual problems of a rendered Rust template: more than MaxD d()
// sites per run (each counted K times for every loop around it; loop nesting is tracked
// by braces, so a loop body must be a block), more than one call-looking token on a line
// besides t/d/p and the keywords (an attribute line has none, `all`, `any`, `not` are cfg combinators, and a macro invocation `name!(` is not one), and what codeRust cannot read.
func CheckRust(src []byte) []string {
	var errs []string
	d := 0
	var stack []bool // one entry per open brace: is it the body of a loop?
	loops := 0
	pop := func() {
		if len(stack) == 0 {
			return
		}
		if stack[len(stack)-1] {
			loops--
		}
		stack = stack[:len(stack)-1]
	}
	for i, l := range strings.Split(string(src), "\n") {
		if bad := unsupportedRust.FindString(l); bad != "" {
			errs = append(errs, fmt.Sprintf("%s:%d: %q is not supported (the checks read a line's code with strings and // comments removed, nothing else)", rustFile, i+1, bad))
		}
		l = codeRust(l)
		if strings.Count(l, "\"")%2 != 0 {
			errs = append(errs, fmt.Sprintf("%s:%d: a string that continues on the next line is not supported", rustFile, i+1))
		}
		rest := strings.TrimSpace(l)
		for strings.HasPrefix(rest, "}") {
			pop()
			rest = strings.TrimSpace(rest[1:])
		}
		loop := loopRustRe.MatchString(rest)
		if loop && !strings.Contains(rest, "{") {
			errs = append(errs, fmt.Sprintf("%s:%d: a loop body must be a block ({ on the loop line)", rustFile, i+1))
		}
		mult := braceMult(loops)
		if loop {
			mult *= K
		}
		d += mult * len(dRustRe.FindAllString(l, -1))
		lastOpen := strings.LastIndex(rest, "{")
		for k := 0; k < len(rest); k++ {
			switch rest[k] {
			case '{':
				isLoop := loop && k == lastOpen && strings.HasSuffix(rest, "{")
				if isLoop {
					loops++
				}
				stack = append(stack, isLoop)
			case '}':
				pop()
			}
		}
		n := 0
		for _, m := range callRustRe.FindAllStringSubmatch(stdWrapRustRe.ReplaceAllString(patHeadRe.ReplaceAllString(l, "$1 let _ = "), "("), -1) {
			// an attribute line has no call (`#[cfg(all(a, not(b)))]`), and `all`, `any` and `not` are the combinators of a cfg predicate
			// a macro invocation (`name!(`) is not a call either: what it expands to is what the truth is about, and the calls in its arguments count
			if !notACallRust[m[1]] && !strings.Contains(m[0], "!") && !strings.HasPrefix(rest, "#[") && !strings.HasPrefix(rest, "#![") {
				n++
			}
		}
		if n > 1 {
			errs = append(errs, fmt.Sprintf("%s:%d: %d call expressions on one line (at most one besides t/d/p)", rustFile, i+1, n))
		}
	}
	errs = append(errs, unusedImportsRust(src)...)
	if d > MaxD {
		errs = append(errs, fmt.Sprintf("%s: %d d() calls per run counting loops %d times (limit %d)", rustFile, d, K, MaxD))
	}
	sort.Strings(errs)
	return errs
}

// unusedImportsRust returns an error for each name that a top-level `use` line of the fixture brings in and no other line mentions: the generated
// main.rs allows `unused_imports` for the fixture module, so `-D warnings` cannot find it. A probe placeholder uses `p`. `use x::y as z` brings in `z`,
// and `self`, glob imports and nested use trees are not checked. A line that ends in `// trait in scope` is not read: a trait is used by method syntax, which no word of the code shows. Only single-line `use` items at the start of a line are read (what the templates write).
func unusedImportsRust(src []byte) []string {
	var names []string
	var code []string
	for i, l := range strings.Split(string(src), "\n") {
		c := codeRust(l)
		if !strings.HasPrefix(c, "use ") || strings.HasSuffix(strings.TrimSpace(l), "// trait in scope") {
			code = append(code, c)
			if strings.Contains(l, "@@PROBE") {
				code = append(code, "p")
			}
			continue
		}
		path := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(c, "use ")), ";")
		if b := strings.Index(path, "{"); b >= 0 {
			path = strings.TrimSuffix(path[b+1:], "}")
		}
		if strings.ContainsAny(path, "{}") {
			continue // a nested use tree: not read
		}
		for _, item := range strings.Split(path, ",") {
			item = strings.TrimSpace(item)
			if k := strings.LastIndex(item, "::"); k >= 0 {
				item = item[k+2:]
			}
			if k := strings.LastIndex(item, " as "); k >= 0 {
				item = strings.TrimSpace(item[k+4:])
			}
			if item != "" && item != "self" && item != "*" && item != "_" {
				names = append(names, fmt.Sprintf("%d:%s", i+1, item))
			}
		}
	}
	var errs []string
	body := strings.Join(code, "\n")
	for _, n := range names {
		line, name, _ := strings.Cut(n, ":")
		if findWord(body, name) < 0 {
			errs = append(errs, fmt.Sprintf("%s:%s: %q is imported and not used", rustFile, line, name))
		}
	}
	return errs
}

// rustWordRe matches each name of the runtime's flow functions as a word.
var rustWordRe = func() map[string]*regexp.Regexp {
	m := map[string]*regexp.Regexp{}
	for _, n := range []string{"sink", "sink_string", "source", "source_string"} {
		m[n] = regexp.MustCompile(`\b` + n + `\b`)
	}
	return m
}()

func buildRust(src []byte, variants []string) (map[string][]byte, []string) {
	src, extra, err := splitFiles(src)
	if err != nil {
		return nil, []string{err.Error()}
	}
	problems := CheckRust(src)
	full := string(src)
	for _, v := range variants {
		// each variant is checked alone: the d() limit of §2.1 counts one run, and a run reaches one variant
		name := variantName(v)
		for _, p := range CheckRust([]byte(v)) {
			problems = append(problems, name+": "+p)
		}
		if d, _, _ := CountRust([]byte(v)); d > MaxDVariant {
			problems = append(problems, fmt.Sprintf("%s: %d d() sites (limit %d per variant)", name, d, MaxDVariant))
		}
	}
	if len(variants) > 0 {
		// the variants are public: the driver of the take's copy calls them (§4.2); the committed driver does not
		body := strings.Join(variants, "\n")
		// each name only when a variant uses it (an unused import fails the checks)
		names := []string{"sink", "sink_string", "source", "source_string"}
		names = slices.DeleteFunc(names, func(n string) bool { return !rustWordRe[n].MatchString(body) })
		full += "\n" + FlowMarker + "\n\nuse crate::rt::{" + strings.Join(names, ", ") + "};\n\n" + body
	}
	probed, perrs := FillProbesRust([]byte(full))
	perrs = append(perrs, WrappedRust(probed)...)
	files := map[string][]byte{rustFile: probed, "main.rs": driverRust}
	for name, text := range extra {
		if !slices.ContainsFunc(rustCrateDirs, func(d string) bool { return strings.HasPrefix(name, d+"/") }) {
			problems = append(problems, fmt.Sprintf("%s: a file of a Rust fixture is fixture.rs or in one of the crate directories %v", name, rustCrateDirs))
		}
		files[name] = text
	}
	return files, append(problems, perrs...)
}

// WrappedRust returns an error for each line of a generated Rust fixture that holds the
// end-recording wrapper, which only take-truth adds, to a copy (§2.4).
func WrappedRust(src []byte) []string {
	var errs []string
	for i, l := range strings.Split(string(src), "\n") {
		if guardRe.MatchString(codeRust(l)) {
			errs = append(errs, fmt.Sprintf("%s:%d: the end-recording wrapper is not part of a committed fixture", rustFile, i+1))
		}
	}
	return errs
}

// CountRust returns the static number of d() sites and t() marks of a Rust fixture.
func CountRust(src []byte) (d, t int, err error) {
	text, _, _ := strings.Cut(string(src), FlowMarker) // the variants are not part of the row's run
	for _, l := range strings.Split(text, "\n") {
		l = codeRust(l)
		d += len(dRustRe.FindAllString(l, -1))
		t += len(tRustRe.FindAllString(l, -1))
	}
	return d, t, nil
}
