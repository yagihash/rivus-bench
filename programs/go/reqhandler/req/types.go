package req

import "strconv"

// Item is the body of a request.
type Item struct {
	Name string
	Qty  int
	Note string
}

// Request is what the decoder makes of the frames.
type Request struct {
	ID   int
	Tag  string
	Item Item
}

// String is the text of a request in the audit line; fmt calls it.
func (r Request) String() string {
	return "req " + strconv.Itoa(r.ID) + " tag=" + r.Tag
}
