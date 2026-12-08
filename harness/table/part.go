package table

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The two fixed n/a reasons of a production that is not a run-time form of its own (Rust: some Reference
// productions; Go: FieldList and Field, which the kinds that contain them cover). A person does not word them
// per row. The test is the production's right-hand side in the Reference:
//
//  1. An alternation is a production that only chooses among other productions (Expression,
//     ExpressionWithBlock, Statement, Pattern, PatternNoTopAlt, OperatorExpression, LoopExpression,
//     RangeExpression, RangePatternBound, ...; an OuterAttribute* prefix or a LoopLabel? that is a row of its
//     own does not change that). Its reason is AlternationReason.
//  2. A part is a production used only inside other productions and with no behaviour outside them
//     (CallParams, MatchArm, StructExprFields, LetChainCondition, TuplePatternItems, ...). Its reason is
//     `part of <kind>: covered by the row of <kind>`, the placeholder being the row id of the covering form,
//     or a list `K1, K2` of them (the same list twice), where a row id is Chapter.Production or, when the
//     covering row is a variant, Chapter.Production#variant. When the part changes control flow or calls, the
//     reason names the variant, which has to exist: a match guard is MatchExpression#guard, a let in a guard
//     MatchExpression#guard-let-chain, a let chain IfExpression#let-chain or
//     PredicateLoopExpression#while-let-chain.
//
// A production that fits neither form because it has run-time behaviour of its own (ExpressionStatement,
// GroupedExpression, closures, ...) stays todo for its template group; there is no third reason.
// ValidatePartReasons fails when a part reason is not exactly that form, when a named kind has no row that is
// not n/a, when a named variant has no row or is n/a (a todo variant is fine: the row exists and its template
// comes later), when a row covers itself, and when an alternation reason is worded differently.
// ValidatePartCovers then reads the Reference of the toolchain and fails when the right-hand side of a named
// kind does not use the part, directly or through the productions it uses (StructPatternField is used by
// StructPatternFields, which StructPattern uses); a production that the Reference gives apart from the grammar
// (the meta item syntax, attributes.MetaItem) is no part, and has a reason of its own. Neither decides whether
// a production is a part or an alternation: that is the person's reading of the Reference, reviewed in the
// table.
const (
	// AlternationReason is the reason of a production that only chooses among other productions.
	AlternationReason = "alternation of other productions: each alternative is a row of its own"
	partPrefix        = "part of "
	partMiddle        = ": covered by the row of "
)

// PartReason is the reason of a production used only inside the productions of covers, each a
// row id (`kind` or `kind#variant`): the rows of the covering forms carry what it does.
func PartReason(covers ...string) string {
	list := strings.Join(covers, ", ")
	return partPrefix + list + partMiddle + list
}

// looksStructural reports whether a reason is worded like a structural one.
func looksStructural(reason string) bool {
	return strings.HasPrefix(reason, "alternation") || strings.HasPrefix(reason, partPrefix)
}

// ValidatePartReasons checks the structural rows (docs/SPEC.md §7): a row with structural set is
// an n/a grammar row whose reason is AlternationReason or exactly the part form, and each row
// id a part reason names exists and is not itself n/a (a kind without a variant needs one of
// its rows that is not n/a). An n/a row without structural has no reason of that form.
func ValidatePartReasons(rows []Row) []string {
	byID := map[string]Row{}
	live := map[string]bool{} // kinds with a row that is not n/a
	for _, r := range rows {
		byID[r.ID()] = r
		if r.State != "n/a" {
			live[r.Kind] = true
		}
	}
	var errs []string
	for _, r := range rows {
		bad := func(format string, a ...any) { errs = append(errs, r.ID()+": "+fmt.Sprintf(format, a...)) }
		switch {
		case r.Structural && (r.Source != "grammar" || r.State != "n/a"):
			bad("structural is for n/a grammar rows")
			continue
		case !r.Structural:
			if r.Source == "grammar" && r.State == "n/a" && looksStructural(r.Reason) {
				bad("the reason is worded like a structural one: set structural, or give a reason of your own")
			}
			continue
		case r.Reason == AlternationReason:
			continue
		case !strings.HasPrefix(r.Reason, partPrefix):
			bad("a structural row has the reason %q or %q", AlternationReason, PartReason("<kind>"))
			continue
		}
		list, rest, ok := strings.Cut(strings.TrimPrefix(r.Reason, partPrefix), partMiddle)
		if !ok || rest != list || list == "" {
			bad("a part row has the reason %q", PartReason("<kind>"))
			continue
		}
		for _, id := range strings.Split(list, ", ") {
			kind, variant, hasVariant := strings.Cut(id, "#")
			switch c, found := byID[id]; {
			case id == r.ID() || kind == r.Kind:
				bad("covered by itself (%s)", id)
			case hasVariant && !found:
				bad("covering row %s does not exist", id)
			case hasVariant && c.State == "n/a":
				bad("covering row %s is n/a (variant %s)", id, variant)
			case !hasVariant && !live[kind]:
				bad("covering kind %s does not exist or has only n/a rows", id)
			}
		}
	}
	sort.Strings(errs)
	return errs
}

// ruleDef matches the definition of a production in the Reference's HTML (`<span … id="grammar-Name" …>…</span> →`) and
// stops at the `</p>` that ends its rule: group 1 is the name and group 2 the right-hand side, which has a link
// (`href="…#grammar-Other"`) for every production it uses.
var ruleDef = regexp.MustCompile(`(?s)<span\b[^>]*\bid="grammar-([A-Za-z0-9_]+)"[^>]*>(?:<a\b[^>]*>[^<]*</a>|[^<]*)</span>[\s\x{a0}]*→(.*?)</p>`)

// ruleHref matches a link to a production in a right-hand side: group 1 is the file it points to (relative, without the
// .html), group 2 the name of the production.
var ruleHref = regexp.MustCompile(`href="([^"#]*)\.html#grammar-([A-Za-z0-9_]+)"`)

// LoadReferenceRHS reads the Reference at dir and returns the right-hand side (HTML) of each production by its kind,
// `Chapter.Name` as in kinds.txt. print.html and grammar.html repeat the chapters and are skipped.
func LoadReferenceRHS(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() || !strings.HasSuffix(rel, ".html") || rel == "print.html" || rel == "grammar.html" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range ruleDef.FindAllSubmatch(b, -1) {
			out[strings.TrimSuffix(rel, ".html")+"."+string(m[1])] = string(m[2])
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("Reference %s: %w", dir, err)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no productions in the Reference %s", dir)
	}
	return out, nil
}

// ValidatePartCovers checks that a part row is really part of the rows its reason names: the right-hand side of each
// named kind in the Reference (rhs, from LoadReferenceRHS) uses the production, directly or through the right-hand sides of
// the productions it uses (a part of a part: `StructPatternField` is used by `StructPatternFields`, which `StructPattern` uses). A kind that the Reference does not have is
// a problem too. ValidatePartReasons has checked the form of the reasons.
func ValidatePartCovers(rows []Row, rhs map[string]string) []string {
	// uses reports whether the right-hand side of kind reaches the production part through links. A link is resolved by
	// its href file (relative to the chapter that holds it), so a production of the same name in another chapter is not it.
	uses := func(kind, part string) bool {
		seen := map[string]bool{kind: true}
		todo := []string{kind}
		for len(todo) > 0 {
			k := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			dir := path.Dir(k[:strings.LastIndex(k, ".")] + ".html")
			for _, m := range ruleHref.FindAllStringSubmatch(rhs[k], -1) {
				target := strings.TrimSuffix(path.Join(dir, m[1]+".html"), ".html") + "." + m[2]
				if target == part {
					return true
				}
				if !seen[target] {
					seen[target] = true
					todo = append(todo, target)
				}
			}
		}
		return false
	}
	var errs []string
	for _, r := range rows {
		if !r.Structural || !strings.HasPrefix(r.Reason, partPrefix) {
			continue
		}
		list, _, ok := strings.Cut(strings.TrimPrefix(r.Reason, partPrefix), partMiddle)
		if !ok {
			continue
		}
		for _, id := range strings.Split(list, ", ") {
			kind, _, _ := strings.Cut(id, "#")
			switch _, found := rhs[kind]; {
			case !found:
				errs = append(errs, fmt.Sprintf("%s: covering kind %s is not a production of the Reference", r.ID(), kind))
			case !uses(kind, r.Kind):
				errs = append(errs, fmt.Sprintf("%s: not part of %s: its right-hand side in the Reference does not use %s", r.ID(), kind, r.Kind))
			}
		}
	}
	sort.Strings(errs)
	return errs
}
