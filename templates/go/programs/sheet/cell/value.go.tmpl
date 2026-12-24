package cell

import "strconv"

// Kind says what a value holds.
type Kind int

const (
	Empty Kind = iota
	Number
	Text
	Failure
)

// Value is what a cell shows: a number, a text, an error or nothing.
type Value struct {
	Kind Kind
	Num  int
	Str  string
}

// Num makes a number value.
func Num(n int) Value {
	return Value{Kind: Number, Num: n}
}

// Str makes a text value.
func Str(s string) Value {
	return Value{Kind: Text, Str: s}
}

// Fail makes an error value with its message.
func Fail(msg string) Value {
	return Value{Kind: Failure, Str: msg}
}

// String is the value as it is shown.
func (v Value) String() string {
	switch v.Kind {
	case Number:
		return strconv.Itoa(v.Num)
	case Text:
		return v.Str
	case Failure:
		return "#" + v.Str
	}
	return ""
}
