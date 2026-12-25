package main

type V10 struct {
	spare int
	next  Visitor
}

func (v *V10) Visit0(n *N0, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V10) Visit1(n *N1, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V10) Visit2(n *N2, x int, t int) int {
	r := n.child.Accept(v.next, x, t)
	if t != 10 {
		return r
	}
	sink(10, r)
	sink(23, v.spare)
	return r + source(10)
}

func (v *V10) Visit3(n *N3, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

type s_V10 struct {
	spare string
	next  s_Visitor
}

func (v *s_V10) Visit0(n *s_N0, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V10) Visit1(n *s_N1, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V10) Visit2(n *s_N2, x string, t int) string {
	r := n.child.Accept(v.next, x, t)
	if t != 10 {
		return r
	}
	sinkString(10, r)
	sinkString(23, v.spare)
	return r + sourceString(10)
}

func (v *s_V10) Visit3(n *s_N3, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

type V11 struct {
	spare int
	next  Visitor
}

func (v *V11) Visit0(n *N0, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V11) Visit1(n *N1, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V11) Visit2(n *N2, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V11) Visit3(n *N3, x int, t int) int {
	r := n.child.Accept(v.next, x, t)
	if t != 11 {
		return r
	}
	sink(11, r)
	sink(24, v.spare)
	return source(11)
}

type s_V11 struct {
	spare string
	next  s_Visitor
}

func (v *s_V11) Visit0(n *s_N0, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V11) Visit1(n *s_N1, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V11) Visit2(n *s_N2, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V11) Visit3(n *s_N3, x string, t int) string {
	r := n.child.Accept(v.next, x, t)
	if t != 11 {
		return r
	}
	sinkString(11, r)
	sinkString(24, v.spare)
	return sourceString(11)
}
