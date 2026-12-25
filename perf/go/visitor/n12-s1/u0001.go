package main

type V5 struct {
	spare int
	next  Visitor
}

func (v *V5) Visit0(n *N0, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V5) Visit1(n *N1, x int, t int) int {
	r := n.child.Accept(v.next, x, t)
	if t != 5 {
		return r
	}
	sink(5, r)
	sink(18, v.spare)
	return r + source(5)
}

func (v *V5) Visit2(n *N2, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V5) Visit3(n *N3, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

type s_V5 struct {
	spare string
	next  s_Visitor
}

func (v *s_V5) Visit0(n *s_N0, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V5) Visit1(n *s_N1, x string, t int) string {
	r := n.child.Accept(v.next, x, t)
	if t != 5 {
		return r
	}
	sinkString(5, r)
	sinkString(18, v.spare)
	return r + sourceString(5)
}

func (v *s_V5) Visit2(n *s_N2, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V5) Visit3(n *s_N3, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

type V6 struct {
	spare int
	next  Visitor
}

func (v *V6) Visit0(n *N0, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V6) Visit1(n *N1, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V6) Visit2(n *N2, x int, t int) int {
	r := n.child.Accept(v.next, x, t)
	if t != 6 {
		return r
	}
	sink(6, r)
	sink(19, v.spare)
	return source(6)
}

func (v *V6) Visit3(n *N3, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

type s_V6 struct {
	spare string
	next  s_Visitor
}

func (v *s_V6) Visit0(n *s_N0, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V6) Visit1(n *s_N1, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V6) Visit2(n *s_N2, x string, t int) string {
	r := n.child.Accept(v.next, x, t)
	if t != 6 {
		return r
	}
	sinkString(6, r)
	sinkString(19, v.spare)
	return sourceString(6)
}

func (v *s_V6) Visit3(n *s_N3, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

type V7 struct {
	spare int
	next  Visitor
}

func (v *V7) Visit0(n *N0, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V7) Visit1(n *N1, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V7) Visit2(n *N2, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V7) Visit3(n *N3, x int, t int) int {
	r := n.child.Accept(v.next, x, t)
	if t != 7 {
		return r
	}
	sink(7, r)
	sink(20, v.spare)
	return r + source(7)
}

type s_V7 struct {
	spare string
	next  s_Visitor
}

func (v *s_V7) Visit0(n *s_N0, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V7) Visit1(n *s_N1, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V7) Visit2(n *s_N2, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V7) Visit3(n *s_N3, x string, t int) string {
	r := n.child.Accept(v.next, x, t)
	if t != 7 {
		return r
	}
	sinkString(7, r)
	sinkString(20, v.spare)
	return r + sourceString(7)
}

type V8 struct {
	spare int
	next  Visitor
}

func (v *V8) Visit0(n *N0, x int, t int) int {
	r := n.child.Accept(v.next, x, t)
	if t != 8 {
		return r
	}
	sink(8, r)
	sink(21, v.spare)
	return r + source(8)
}

func (v *V8) Visit1(n *N1, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V8) Visit2(n *N2, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V8) Visit3(n *N3, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

type s_V8 struct {
	spare string
	next  s_Visitor
}

func (v *s_V8) Visit0(n *s_N0, x string, t int) string {
	r := n.child.Accept(v.next, x, t)
	if t != 8 {
		return r
	}
	sinkString(8, r)
	sinkString(21, v.spare)
	return r + sourceString(8)
}

func (v *s_V8) Visit1(n *s_N1, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V8) Visit2(n *s_N2, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V8) Visit3(n *s_N3, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

type V9 struct {
	spare int
	next  Visitor
}

func (v *V9) Visit0(n *N0, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V9) Visit1(n *N1, x int, t int) int {
	r := n.child.Accept(v.next, x, t)
	if t != 9 {
		return r
	}
	sink(9, r)
	sink(22, v.spare)
	return r + source(9)
}

func (v *V9) Visit2(n *N2, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

func (v *V9) Visit3(n *N3, x int, t int) int {
	return n.child.Accept(v.next, x, t)
}

type s_V9 struct {
	spare string
	next  s_Visitor
}

func (v *s_V9) Visit0(n *s_N0, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V9) Visit1(n *s_N1, x string, t int) string {
	r := n.child.Accept(v.next, x, t)
	if t != 9 {
		return r
	}
	sinkString(9, r)
	sinkString(22, v.spare)
	return r + sourceString(9)
}

func (v *s_V9) Visit2(n *s_N2, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}

func (v *s_V9) Visit3(n *s_N3, x string, t int) string {
	return n.child.Accept(v.next, x, t)
}
