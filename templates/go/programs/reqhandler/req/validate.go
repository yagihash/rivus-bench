package req

// Err is the reason a request is refused.
type Err int

const (
	OK Err = iota
	ZeroQty
	LongTag
)

// Validate checks a request: a zero quantity and a tag of more than six bytes are refused.
func Validate(r Request) Err {
	switch {
	case r.Item.Qty == 0:
		return ZeroQty
	case len(r.Tag) > 6:
		return LongTag
	}
	return OK
}

// Status is the response status of a refusal.
func (e Err) Status() int {
	switch e {
	case ZeroQty:
		return 422
	case LongTag:
		return 431
	}
	return 200
}

// Text is the response body of a refusal.
func (e Err) Text() string {
	if e == ZeroQty {
		return "zero quantity"
	}
	return "tag too long"
}
