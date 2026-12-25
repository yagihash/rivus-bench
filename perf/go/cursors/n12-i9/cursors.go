package main

type Cursor interface {
	Next() bool
	Value() int
}

type Node1 struct {
	val  int
	next *Node1
}

type C0 struct {
	data []int
	pos  int
}

func (c *C0) Next() bool {
	c.pos++
	return c.pos < len(c.data)
}

func (c *C0) Value() int {
	return c.data[c.pos]
}

type C1 struct {
	cur  *Node1
	rest *Node1
}

func (c *C1) Next() bool {
	c.cur = c.rest
	if c.cur == nil {
		return false
	}
	c.rest = c.cur.next
	return true
}

func (c *C1) Value() int {
	return c.cur.val
}

type C2 struct {
	first  int
	second int
	state  int
}

func (c *C2) Next() bool {
	c.state++
	return c.state <= 2
}

func (c *C2) Value() int {
	if c.state == 1 {
		return c.first
	}
	return c.second
}

type C3 struct {
	ring []int
	head int
	step int
}

func (c *C3) Next() bool {
	c.step++
	return c.step <= len(c.ring)
}

func (c *C3) Value() int {
	return c.ring[(c.head+c.step-1)%len(c.ring)]
}

type C4 struct {
	rev []int
	pos int
}

func (c *C4) Next() bool {
	if c.pos == 0 {
		return false
	}
	c.pos--
	return true
}

func (c *C4) Value() int {
	return c.rev[c.pos]
}

type C5 struct {
	front []int
	back  []int
	cur   int
}

func (c *C5) Next() bool {
	if len(c.front) == 0 {
		for len(c.back) > 0 {
			last := len(c.back) - 1
			c.front = append(c.front, c.back[last])
			c.back = c.back[:last]
		}
	}
	if len(c.front) == 0 {
		return false
	}
	last := len(c.front) - 1
	c.cur = c.front[last]
	c.front = c.front[:last]
	return true
}

func (c *C5) Value() int {
	return c.cur
}

type C6 struct {
	even []int
	odd  []int
	pos  int
}

func (c *C6) Next() bool {
	c.pos++
	return c.pos < len(c.even)+len(c.odd)
}

func (c *C6) Value() int {
	if c.pos%2 == 0 {
		return c.even[c.pos/2]
	}
	return c.odd[c.pos/2]
}

type C7 struct {
	data  []int
	order []int
	pos   int
}

func (c *C7) Next() bool {
	c.pos++
	return c.pos < len(c.order)
}

func (c *C7) Value() int {
	return c.data[c.order[c.pos]]
}

type C8 struct {
	chunks [][]int
	chunk  int
	off    int
}

func (c *C8) Next() bool {
	c.off++
	for c.chunk < len(c.chunks) && c.off >= len(c.chunks[c.chunk]) {
		c.chunk++
		c.off = 0
	}
	return c.chunk < len(c.chunks)
}

func (c *C8) Value() int {
	return c.chunks[c.chunk][c.off]
}

type s_Cursor interface {
	Next() bool
	Value() string
}

type s_Node1 struct {
	val  string
	next *s_Node1
}

type s_C0 struct {
	data []string
	pos  int
}

func (c *s_C0) Next() bool {
	c.pos++
	return c.pos < len(c.data)
}

func (c *s_C0) Value() string {
	return c.data[c.pos]
}

type s_C1 struct {
	cur  *s_Node1
	rest *s_Node1
}

func (c *s_C1) Next() bool {
	c.cur = c.rest
	if c.cur == nil {
		return false
	}
	c.rest = c.cur.next
	return true
}

func (c *s_C1) Value() string {
	return c.cur.val
}

type s_C2 struct {
	first  string
	second string
	state  int
}

func (c *s_C2) Next() bool {
	c.state++
	return c.state <= 2
}

func (c *s_C2) Value() string {
	if c.state == 1 {
		return c.first
	}
	return c.second
}

type s_C3 struct {
	ring []string
	head int
	step int
}

func (c *s_C3) Next() bool {
	c.step++
	return c.step <= len(c.ring)
}

func (c *s_C3) Value() string {
	return c.ring[(c.head+c.step-1)%len(c.ring)]
}

type s_C4 struct {
	rev []string
	pos int
}

func (c *s_C4) Next() bool {
	if c.pos == 0 {
		return false
	}
	c.pos--
	return true
}

func (c *s_C4) Value() string {
	return c.rev[c.pos]
}

type s_C5 struct {
	front []string
	back  []string
	cur   string
}

func (c *s_C5) Next() bool {
	if len(c.front) == 0 {
		for len(c.back) > 0 {
			last := len(c.back) - 1
			c.front = append(c.front, c.back[last])
			c.back = c.back[:last]
		}
	}
	if len(c.front) == 0 {
		return false
	}
	last := len(c.front) - 1
	c.cur = c.front[last]
	c.front = c.front[:last]
	return true
}

func (c *s_C5) Value() string {
	return c.cur
}

type s_C6 struct {
	even []string
	odd  []string
	pos  int
}

func (c *s_C6) Next() bool {
	c.pos++
	return c.pos < len(c.even)+len(c.odd)
}

func (c *s_C6) Value() string {
	if c.pos%2 == 0 {
		return c.even[c.pos/2]
	}
	return c.odd[c.pos/2]
}

type s_C7 struct {
	data  []string
	order []int
	pos   int
}

func (c *s_C7) Next() bool {
	c.pos++
	return c.pos < len(c.order)
}

func (c *s_C7) Value() string {
	return c.data[c.order[c.pos]]
}

type s_C8 struct {
	chunks [][]string
	chunk  int
	off    int
}

func (c *s_C8) Next() bool {
	c.off++
	for c.chunk < len(c.chunks) && c.off >= len(c.chunks[c.chunk]) {
		c.chunk++
		c.off = 0
	}
	return c.chunk < len(c.chunks)
}

func (c *s_C8) Value() string {
	return c.chunks[c.chunk][c.off]
}
