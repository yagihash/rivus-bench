package conf

import "strconv"

// Entry is one "key = value" line.
type Entry struct {
	Key string
	Val string
}

// ParseError says what is wrong with a file and on which line.
type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string {
	return "line " + strconv.Itoa(e.Line) + ": " + e.Msg
}

// Parse reads the entries of the tokens. A line that is not "word = word" is an error, and so is a number that is not one.
func Parse(toks []Tok) ([]Entry, error) {
	var es []Entry
	line := 1
	for i := 0; i < len(toks); i++ {
		switch toks[i].Kind {
		case NL:
			line++
		case Word:
			if i+2 >= len(toks) || toks[i+1].Kind != Eq || toks[i+2].Kind != Word {
				return nil, &ParseError{Line: line, Msg: "no value for " + toks[i].Text}
			}
			e := Entry{Key: toks[i].Text, Val: toks[i+2].Text}
			if err := check(e, line); err != nil {
				return nil, err
			}
			es = append(es, e)
			i += 2
		default:
			return nil, &ParseError{Line: line, Msg: "unexpected ="}
		}
	}
	return es, nil
}

// check refuses a number key whose value is not a number.
func check(e Entry, line int) error {
	switch e.Key {
	case "port", "ttl":
		if _, err := strconv.Atoi(e.Val); err != nil {
			return &ParseError{Line: line, Msg: "bad number " + e.Val}
		}
	}
	return nil
}
