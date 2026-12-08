package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// splitProduction names a production that is split into variant rows by machine, and the
// nonterminals of its alternatives that are not part of the variant (the operands).
type splitProduction struct {
	kind     string   // Chapter.Production, as in kinds.txt
	skip     []string // nonterminals to ignore: the operands `Expression`
	optional string   // a literal that may precede the alternative and is not a variant (`-?` of LiteralPattern)
}

// splitProductions are the productions split by machine (see "Machine splits" in the doc of main.go). The list says which
// productions; the variants come from the alternatives of their right-hand sides in the Reference.
var splitProductions = []splitProduction{
	{kind: "expressions/literal-expr.LiteralExpression"},
	{kind: "patterns.LiteralPattern", optional: "-"},
	{kind: "expressions/operator-expr.ArithmeticOrLogicalExpression", skip: []string{"Expression"}},
	{kind: "expressions/operator-expr.ComparisonExpression", skip: []string{"Expression"}},
	{kind: "expressions/operator-expr.CompoundAssignmentExpression", skip: []string{"Expression"}},
}

var (
	// spanItem is a token of a right-hand side: a nonterminal or token reference (`grammar-text`,
	// its text is the name) or a terminal (`grammar-literal`, its text is the lexeme).
	spanItem = regexp.MustCompile(`<span class="grammar-(text|literal)">(?:<a\b[^>]*>)?([^<]*)(?:</a>)?</span>(<sup>\?</sup>)?`)
	tags     = regexp.MustCompile(`<[^>]*>`)
)

// rhs returns the alternatives of a production's right-hand side, each as its items. A
// production is found by its definition (`id="grammar-Name"` … `→`); the right-hand side ends at the `</p>`.
func rhs(dir, kind string) ([][]item, error) {
	chapter, name, _ := strings.Cut(kind, ".")
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(chapter)+".html"))
	if err != nil {
		return nil, err
	}
	s := string(b)
	loc := regexp.MustCompile(`id="grammar-` + regexp.QuoteMeta(name) + `"[^>]*>(?:<a\b[^>]*>[^<]*</a>|[^<]*)</span>[\s\x{a0}]*→`).FindStringIndex(s)
	if loc == nil {
		return nil, fmt.Errorf("%s: production not found in %s.html", kind, chapter)
	}
	body := s[loc[1]:]
	end := strings.Index(body, "</p>")
	if end < 0 {
		return nil, fmt.Errorf("%s: the right-hand side has no end", kind)
	}
	var alts [][]item
	for _, alt := range strings.Split(body[:end], "<br>") {
		alt = strings.TrimSpace(alt)
		if alt == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(alt, "|"); ok {
			alt = rest
		}
		var items []item
		for _, m := range spanItem.FindAllStringSubmatch(alt, -1) {
			items = append(items, item{terminal: m[1] == "literal", text: html.UnescapeString(m[2]), optional: m[3] != ""})
		}
		// Whatever is outside the spans (`|` and spaces only) must not hide a token.
		if rest := strings.TrimSpace(strings.Trim(strings.TrimSpace(tags.ReplaceAllString(spanItem.ReplaceAllString(alt, ""), "")), "|")); rest != "" {
			return nil, fmt.Errorf("%s: unread text %q in an alternative", kind, rest)
		}
		alts = append(alts, items)
	}
	return alts, nil
}

type item struct {
	terminal, optional bool
	text               string
}

// lexemes returns the variant lexemes of a split production, one per alternative of its
// right-hand side, in the order of the Reference. An alternative that is a nonterminal naming
// another split production (LiteralPattern → `-`? LiteralExpression) stands for that production's lexemes.
func lexemes(dir string, p splitProduction) ([]string, error) {
	alts, err := rhs(dir, p.kind)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, alt := range alts {
		var rest []item
		for _, it := range alt {
			switch {
			case !it.terminal && slices.Contains(p.skip, it.text):
			case it.terminal && it.optional && it.text == p.optional:
			default:
				rest = append(rest, it)
			}
		}
		if len(rest) != 1 {
			return nil, fmt.Errorf("%s: an alternative has %d variant tokens, want 1: %v", p.kind, len(rest), alt)
		}
		it := rest[0]
		if !it.terminal {
			if i := slices.IndexFunc(splitProductions, func(q splitProduction) bool { return strings.HasSuffix(q.kind, "."+it.text) }); i >= 0 && splitProductions[i].kind != p.kind {
				sub, err := lexemes(dir, splitProductions[i])
				if err != nil {
					return nil, err
				}
				out = append(out, sub...)
				continue
			}
		}
		if it.text == "" || strings.ContainsAny(it.text, " \t") {
			return nil, fmt.Errorf("%s: bad lexeme %q", p.kind, it.text)
		}
		out = append(out, it.text)
	}
	return out, nil
}

// splitList returns the `<Kind> <lexeme>` lines of splitProductions (operators.txt).
func splitList(dir string) ([]string, error) {
	var out []string
	for _, p := range splitProductions {
		lx, err := lexemes(dir, p)
		if err != nil {
			return nil, err
		}
		for _, l := range lx {
			out = append(out, p.kind+" "+l)
		}
	}
	return out, nil
}
