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
var shadowRe = regexp.MustCompile(`\b(?:final|var|const|let(?:\s+mut)?|int|String|bool|double|num|dynamic|Object\??)\s+(t|d|p|source|sink)\b|^\s*(?:\w+\s*,\s*)*(t|d|p|source|sink)\s*(?:,\s*\w+\s*)*:=`)

// checkProbeShadow reports the entries whose body declares a local named like a probe function.
func checkProbeShadow(ms []table.Meaning) (errs []string) {
	for _, m := range ms {
		for _, l := range m.Body {
			if mm := shadowRe.FindStringSubmatch(l); mm != nil {
				errs = append(errs, fmt.Sprintf("%s: body line %q declares %q, which hides the probe function of that name", m.Row, l, mm[1]+mm[2]))
			}
		}
	}
	return errs
}
