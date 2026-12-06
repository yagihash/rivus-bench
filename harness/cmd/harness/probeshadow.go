package main

import (
	"fmt"
	"regexp"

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
