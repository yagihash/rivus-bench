package table

import (
	"fmt"
	"sort"

	"github.com/yagihash/rivus-bench/grammar/rust/lexical"
)

// ValidateLexical checks the Rust rows against the lexical chapters (grammar/rust/lexical): a row
// of a lexical chapter is n/a with the reason lexical.ReasonFor gives, and no other row has one
// of those reasons. The reason is not the person's choice (see the doc of grammar/rust/lexical).
func ValidateLexical(rows []Row) []string {
	var errs []string
	for _, r := range rows {
		bad := func(format string, a ...any) { errs = append(errs, r.ID()+": "+fmt.Sprintf(format, a...)) }
		switch {
		case r.Source != "grammar":
		case lexical.Is(r.Kind):
			if r.State != "n/a" || r.Reason != lexical.ReasonFor(r.Kind) {
				bad("a row of a lexical chapter is n/a with the reason %q", lexical.ReasonFor(r.Kind))
			}
		case r.State == "n/a" && lexical.IsReason(r.Reason):
			bad("the lexical reason is only for the rows of the lexical chapters %v", lexical.Chapters)
		}
	}
	sort.Strings(errs)
	return errs
}
