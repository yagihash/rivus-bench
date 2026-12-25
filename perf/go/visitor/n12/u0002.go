package main

type V10 struct {
	spare int
}

func (v *V10) Visit0(n *N0, x int) int {
	return n.child.Accept(v, x)
}

func (v *V10) Visit1(n *N1, x int) int {
	return n.child.Accept(v, x)
}

func (v *V10) Visit2(n *N2, x int) int {
	r := n.child.Accept(v, x)
	sink(10, r)
	sink(23, v.spare)
	return r + source(10)
}

func (v *V10) Visit3(n *N3, x int) int {
	return n.child.Accept(v, x)
}

type s_V10 struct {
	spare string
}

func (v *s_V10) Visit0(n *s_N0, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V10) Visit1(n *s_N1, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V10) Visit2(n *s_N2, x string) string {
	r := n.child.Accept(v, x)
	sinkString(10, r)
	sinkString(23, v.spare)
	return r + sourceString(10)
}

func (v *s_V10) Visit3(n *s_N3, x string) string {
	return n.child.Accept(v, x)
}

type V11 struct {
	spare int
}

func (v *V11) Visit0(n *N0, x int) int {
	return n.child.Accept(v, x)
}

func (v *V11) Visit1(n *N1, x int) int {
	return n.child.Accept(v, x)
}

func (v *V11) Visit2(n *N2, x int) int {
	return n.child.Accept(v, x)
}

func (v *V11) Visit3(n *N3, x int) int {
	r := n.child.Accept(v, x)
	sink(11, r)
	sink(24, v.spare)
	return source(11)
}

type s_V11 struct {
	spare string
}

func (v *s_V11) Visit0(n *s_N0, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V11) Visit1(n *s_N1, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V11) Visit2(n *s_N2, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V11) Visit3(n *s_N3, x string) string {
	r := n.child.Accept(v, x)
	sinkString(11, r)
	sinkString(24, v.spare)
	return sourceString(11)
}
