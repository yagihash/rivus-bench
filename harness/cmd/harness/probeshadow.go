package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/table"
)

// shadowRe finds a body line that declares a local named like a probe function (t, d, p, source,
// sink). In Dart a local hides the function in its whole block, also before the declaration, so
// the probe at the top of the variant would call the local (a compile error or a wrong call).
// Go and Rust only hide it after the declaration, where no probe is written, so checkProbeShadow
// is for Dart only. (It is here, not in harness/table: the Rust inputs hash covers that package.)
var shadowRe = regexp.MustCompile(
	// a typed or var/final/const declaration, a typed parameter or a typed pattern variable: `<type> p =`, `Pair p;`, `(int p)`, `case [var p]`
	`\b([A-Za-z_]\w*)(?:<[^<>;()]*>)?\??\s+(t|d|p|source|sink)\s*(?:[=;,)\]}]|$)` +
		// a destructuring declaration: `var (p, x) =`, `final (a, p) =`
		`|\b(?:var|final)\s*\([^()]*\b(t|d|p|source|sink)\b[^()]*\)` +
		// an untyped closure parameter: `(p) =>`, `(p, x) {`, `p =>`
		`|\(\s*(t|d|p|source|sink)\s*(?:,[^()]*)?\)\s*(?:=>|\{|async)|\b(t|d|p|source|sink)\s*=>` +
		// a catch variable: `catch (p)`, `catch (e, p)`
		`|\bcatch\s*\(\s*(?:\w+\s*,\s*)?(t|d|p|source|sink)\s*[,)]` +
		// Go: `a, p := f()`
		`|^\s*(?:\w+\s*,\s*)*(t|d|p|source|sink)\s*(?:,\s*\w+\s*)*:=`)

// notTypes are words that can stand in front of a name without declaring it.
var notTypes = map[string]bool{"return": true, "await": true, "throw": true, "yield": true, "else": true, "case": true, "in": true, "is": true, "as": true, "new": true}

// shadowed returns the probe name that line l declares as a local, or "".
func shadowed(l string) string {
	for _, mm := range shadowRe.FindAllStringSubmatch(l, -1) {
		if mm[1] != "" && notTypes[mm[1]] {
			continue
		}
		for _, g := range mm[2:] {
			if g != "" {
				return g
			}
		}
	}
	return ""
}

// checkProbeShadow reports the entries whose body declares a local named like a probe function.
func checkProbeShadow(ms []table.Meaning) (errs []string) {
	for _, m := range ms {
		for _, l := range m.Body {
			if n := shadowed(l); n != "" {
				errs = append(errs, fmt.Sprintf("%s: body line %q declares %q, which hides the probe function of that name", m.Row, l, n))
			}
		}
	}
	return errs
}

var (
	slotRe = regexp.MustCompile(`\{(T|N|L|SRC|SINK|K|K2)\}`)
	typeRe = regexp.MustCompile(`\b(class|mixin|enum|extension)\b`)
)

// shadowedDecls returns the lines of top-level Dart code that declare a local or a parameter named like a probe function, with the
// name. A name outside every parenthesis at the top level or directly in a class body is a top-level declaration or a class member,
// not a local, and is not reported.
func shadowedDecls(lines []string) (bad [][2]string) {
	var classes []bool // one per open brace: whether it opens a class body
	parens, head := 0, ""
	for _, l := range lines {
		// which positions of the line are at member level
		member := make([]bool, len(l))
		for i, c := range l {
			member[i] = parens == 0 && (len(classes) == 0 || classes[len(classes)-1])
			switch c {
			case '(':
				parens++
			case ')':
				parens--
			case '{':
				classes = append(classes, typeRe.MatchString(head))
				head = ""
				continue
			case '}':
				if len(classes) > 0 {
					classes = classes[:len(classes)-1]
				}
				head = ""
				continue
			case ';':
				head = ""
				continue
			}
			head += string(c)
		}
		head += " "
		for _, mm := range shadowRe.FindAllStringSubmatchIndex(l, -1) {
			if mm[2] >= 0 && notTypes[l[mm[2]:mm[3]]] {
				continue
			}
			for g := 4; g < len(mm); g += 2 {
				if mm[g] >= 0 && !member[mm[g]] {
					bad = append(bad, [2]string{l, l[mm[g]:mm[g+1]]})
				}
			}
		}
	}
	return bad
}

// checkAxesProbeShadow is checkProbeShadow for the Dart axes tables: the decls, and the flow and ctrl bodies.
func checkAxesProbeShadow(tables map[string]axes.Table) (errs []string) {
	unslot := func(ls []string) (out []string) {
		for _, l := range ls {
			out = append(out, slotRe.ReplaceAllString(l, "$1"))
		}
		return out
	}
	for _, axis := range slices.Sorted(maps.Keys(tables)) {
		for _, v := range tables[axis].Variants {
			report := func(part, line, name string) {
				errs = append(errs, fmt.Sprintf("%s: %s line %q declares %q, which hides the probe function of that name", axes.ID(axis, v.Name), part, line, name))
			}
			for _, b := range shadowedDecls(unslot(v.Decls)) {
				report("decls", b[0], b[1])
			}
			for _, body := range []struct {
				part  string
				lines []string
			}{{"flow", v.Flow}, {"ctrl", v.Ctrl}} {
				for _, l := range unslot(body.lines) {
					if n := shadowed(l); n != "" {
						report(body.part, l, n)
					}
				}
			}
		}
	}
	return errs
}
