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
