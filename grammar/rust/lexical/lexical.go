// Package lexical is the one place that says which Rust Reference chapters are lexical
// and what the n/a reason of their rows is. The table check (harness/table) and nothing else
// decides from it; a person does not choose the reason per row.
//
// Lexical chapters are `n/a: lexical` mechanically. They are tokens, comments, identifiers, whitespace,
// input-format, keywords and shebang (Chapters). `check-grammar -lang rust` fails when a row of those
// chapters is not n/a with the fixed reason of this package, and when a row outside them claims that
// reason. The RESERVED_* productions (tokens.RESERVED_*, identifiers.RESERVED_RAW_IDENTIFIER,
// keywords.RESERVED_KEYWORDS) are a named exception that still counts as lexical: their fixed reason is
// "a reserved form; using it does not compile in edition 2024". Lexical productions are kept in kinds.txt (the
// lister stays mechanical). COVERAGE counts the lexical rows apart from the n/a rows a person decided.
package lexical

import "strings"

// Chapters are the lexical chapters of the Reference: their productions describe the
// source text and the tokens, not forms with control flow or calls of their own.
var Chapters = []string{"tokens", "comments", "identifiers", "whitespace", "input-format", "keywords", "shebang"}

const (
	// Reason is the n/a reason of every lexical row.
	Reason = "lexical production (a token, literal form or character class): no control flow or calls of its own; the expression that contains it is a row of its own"
	// ReservedReason is the reason of the lexical rows whose production is a RESERVED_* form. They are
	// still lexical rows (Is is true, coverage counts them as lexical); only the reason is more specific.
	ReservedReason = "a reserved form; using it does not compile in edition 2024"
)

// Is reports whether kind (`chapter.Production`) is a production of a lexical chapter.
func Is(kind string) bool {
	chapter, _, _ := strings.Cut(kind, ".")
	for _, c := range Chapters {
		if chapter == c {
			return true
		}
	}
	return false
}

// ReasonFor returns the reason the lexical row of kind has to carry.
func ReasonFor(kind string) string {
	_, prod, _ := strings.Cut(kind, ".")
	if strings.HasPrefix(prod, "RESERVED_") {
		return ReservedReason
	}
	return Reason
}

// IsReason reports whether reason is one of the two fixed reasons.
func IsReason(reason string) bool { return reason == Reason || reason == ReservedReason }
