package table

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// Operator is one line of grammar/<lang>/operators.txt: a kind and an operator lexeme.
type Operator struct{ Kind, Lexeme string }

// ParseOperators reads the lines `<Kind> <lexeme>` of an operators.txt.
func ParseOperators(data []byte) ([]Operator, error) {
	var ops []Operator
	for _, l := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		kind, lexeme, ok := strings.Cut(l, " ")
		if !ok || kind == "" || lexeme == "" || strings.Contains(lexeme, " ") {
			return nil, fmt.Errorf("operators.txt: bad line %q (want <Kind> <lexeme>)", l)
		}
		ops = append(ops, Operator{kind, lexeme})
	}
	return ops, nil
}

// LoadOperators reads an operators.txt file.
func LoadOperators(path string) ([]Operator, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseOperators(data)
}

// symbolNames spell the characters of operator lexemes, so that a variant fits
// the fixture id ([a-z0-9-]) and stays unique: "+" is "plus", "??=" is "question-question-eq".
var symbolNames = map[rune]string{
	'&': "amp", '|': "bar", '^': "caret", '=': "eq", '!': "bang", '<': "lt", '>': "gt",
	'+': "plus", '-': "minus", '~': "tilde", '/': "slash", '*': "star", '%': "percent", '?': "question",
}

// OperatorVariant is the variant of the machine row of an operator lexeme.
// A lexeme of letters (a keyword such as Go's `break`) stands for itself, and a
// `:` separates parts: `break:label` is "break-label".
func OperatorVariant(lexeme string) (string, error) {
	var parts []string
	for _, seg := range strings.Split(lexeme, ":") {
		if seg != "" && strings.Trim(seg, "abcdefghijklmnopqrstuvwxyz") == "" {
			parts = append(parts, seg)
			continue
		}
		// A Reference token name (Rust's CHAR_LITERAL) is lower-cased: "char-literal".
		if seg != "" && strings.Trim(seg, "ABCDEFGHIJKLMNOPQRSTUVWXYZ_") == "" {
			parts = append(parts, strings.ReplaceAll(strings.ToLower(seg), "_", "-"))
			continue
		}
		for _, c := range seg {
			n, ok := symbolNames[c]
			if !ok {
				return "", fmt.Errorf("operator %q: no name for %q in symbolNames", lexeme, c)
			}
			parts = append(parts, n)
		}
	}
	return strings.Join(parts, "-"), nil
}

// OperatorLexeme is the inverse of OperatorVariant for the symbol operators of Dart:
// "question-question-eq" is "??=". Letter keywords are not handled.
func OperatorLexeme(variant string) (string, error) {
	var b strings.Builder
	for _, part := range strings.Split(variant, "-") {
		found := false
		for c, n := range symbolNames {
			if n == part {
				b.WriteRune(c)
				found = true
			}
		}
		if !found {
			return "", fmt.Errorf("variant %q: %q is not a symbol name", variant, part)
		}
	}
	return b.String(), nil
}

// ValidateOperators checks that every listed operator has a `split: machine` row
// (kind, variant = OperatorVariant) and that no machine row names an unlisted one.
func ValidateOperators(rows []Row, ops []Operator) []string {
	var errs []string
	want := map[string]string{} // row id -> lexeme
	for _, o := range ops {
		v, err := OperatorVariant(o.Lexeme)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		id := o.Kind + "#" + v
		if prev, dup := want[id]; dup {
			errs = append(errs, fmt.Sprintf("%s: operators %q and %q give the same variant", id, prev, o.Lexeme))
		}
		want[id] = o.Lexeme
	}
	have := map[string]bool{}
	for _, r := range rows {
		if r.Split != "machine" || r.Source != "grammar" {
			continue
		}
		have[r.ID()] = true
		if _, ok := want[r.ID()]; !ok {
			errs = append(errs, r.ID()+": machine row names an operator that is not in operators.txt")
		}
	}
	for id, lexeme := range want {
		if !have[id] {
			errs = append(errs, fmt.Sprintf("%s: operator %q has no machine row", id, lexeme))
		}
	}
	sort.Strings(errs)
	return errs
}

// ValidateMachineKinds checks that every kind in operators.txt is split by machine only: a row of
// such a kind that is not a `split: machine` variant row (the unsplit `-` row, or a hand row) is an
// error. Rust uses it; Dart and Go keep hand rows next to the machine rows of the same kind.
func ValidateMachineKinds(rows []Row, ops []Operator) []string {
	kinds := map[string]bool{}
	for _, o := range ops {
		kinds[o.Kind] = true
	}
	var errs []string
	for _, r := range rows {
		if kinds[r.Kind] && r.Source == "grammar" && (r.Split != "machine" || r.Variant == "-") {
			errs = append(errs, r.ID()+": the variants of this kind are split by machine (operators.txt): no hand or unsplit row")
		}
	}
	sort.Strings(errs)
	return errs
}
