package main

type Node interface {
	Accept(v Visitor, x int) int
}

type Visitor interface {
	Visit0(n *N0, x int) int
	Visit1(n *N1, x int) int
}

type N0 struct {
	child Node
}

func (n *N0) Accept(v Visitor, x int) int {
	return v.Visit0(n, x)
}

func new0() Node {
	return &N0{child: new1()}
}

type N1 struct {
	child Node
}

func (n *N1) Accept(v Visitor, x int) int {
	return v.Visit1(n, x)
}

func new1() Node {
	return &N1{child: &Leaf{}}
}

type Leaf struct{}

func (n *Leaf) Accept(v Visitor, x int) int {
	return x
}

type s_Node interface {
	Accept(v s_Visitor, x string) string
}

type s_Visitor interface {
	Visit0(n *s_N0, x string) string
	Visit1(n *s_N1, x string) string
}

type s_N0 struct {
	child s_Node
}

func (n *s_N0) Accept(v s_Visitor, x string) string {
	return v.Visit0(n, x)
}

func s_new0() s_Node {
	return &s_N0{child: s_new1()}
}

type s_N1 struct {
	child s_Node
}

func (n *s_N1) Accept(v s_Visitor, x string) string {
	return v.Visit1(n, x)
}

func s_new1() s_Node {
	return &s_N1{child: &s_Leaf{}}
}

type s_Leaf struct{}

func (n *s_Leaf) Accept(v s_Visitor, x string) string {
	return x
}
