package table

import (
	"regexp"
	"sort"
	"strings"
)

// experimentRe is the fixed form of the mark: "experimental <flag>: <reason>" (docs/SPEC.md §7).
var experimentRe = regexp.MustCompile(`^experimental ([a-z][a-z0-9]*(?:-[a-z0-9]+)*): \S`)

// Experiment returns the flag name of an n/a reason that starts with "experimental", and whether
// the reason is marked at all. A reason that starts with the word but not in the fixed form
// returns marked=true and an empty flag.
func Experiment(reason string) (flag string, marked bool) {
	if reason != "experimental" && !strings.HasPrefix(reason, "experimental ") && !strings.HasPrefix(reason, "experimental:") {
		return "", false
	}
	if m := experimentRe.FindStringSubmatch(reason); m != nil {
		return m[1], true
	}
	return "", true
}

// Experiments lists the distinct flag names that n/a rows are marked with, sorted.
func Experiments(rows []Row) []string {
	set := map[string]bool{}
	for _, r := range rows {
		if r.State != "n/a" {
			continue
		}
		if f, _ := Experiment(r.Reason); f != "" {
			set[f] = true
		}
	}
	var flags []string
	for f := range set {
		flags = append(flags, f)
	}
	sort.Strings(flags)
	return flags
}
