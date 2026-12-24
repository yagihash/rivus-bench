// Package lex splits the text of a formula into tokens.
package lex

import (
	"errors"
	"strconv"
	"strings"
)

// Kind is the class of a token.
type Kind int

const (
	End Kind = iota
	Number
	Name
	Quoted
	Symbol
)

// Token is one word of a formula.
type Token struct {
	Kind Kind
	Text string
	Num  int
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isLetter(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_'
}

// Scan returns the tokens of a formula, with an End token last.
func Scan(src string) ([]Token, error) {
	var toks []Token
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == ' ':
			i++
		case isDigit(c):
			j := i
			for j < len(src) && isDigit(src[j]) {
				j++
			}
			n, err := strconv.Atoi(src[i:j])
			if err != nil {
				return nil, err
			}
			toks = append(toks, Token{Kind: Number, Text: src[i:j], Num: n})
			i = j
		case isLetter(c):
			j := i
			for j < len(src) && (isLetter(src[j]) || isDigit(src[j])) {
				j++
			}
			toks = append(toks, Token{Kind: Name, Text: src[i:j]})
			i = j
		case c == '"':
			end := strings.IndexByte(src[i+1:], '"')
			if end < 0 {
				return nil, errors.New("open quote")
			}
			toks = append(toks, Token{Kind: Quoted, Text: src[i+1 : i+1+end]})
			i += end + 2
		case strings.IndexByte("+-*/&(),:<>=", c) >= 0:
			toks = append(toks, Token{Kind: Symbol, Text: src[i : i+1]})
			i++
		default:
			return nil, errors.New("unexpected " + src[i:i+1])
		}
	}
	return append(toks, Token{Kind: End}), nil
}
