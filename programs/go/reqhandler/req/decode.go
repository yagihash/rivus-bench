package req

import (
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/reqhandler/fakes"
)

// Decode reads a header frame and a body frame from c into r, and says whether both were there in that order.
func Decode(c *fakes.Conn, r *Request) bool {
	h := c.Read()
	b := c.Read()
	if h.Kind != 1 || b.Kind != 2 {
		return false
	}
	r.ID = h.N
	r.Tag = strings.TrimSpace(h.Text)
	r.Item = Item{Name: b.Text, Qty: b.N}
	return true
}
