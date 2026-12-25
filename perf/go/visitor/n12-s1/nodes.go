package main

type Node interface {
	Accept(v Visitor, x int, t int) int
}

type Visitor interface {
	Visit0(n *N0, x int, t int) int
	Visit1(n *N1, x int, t int) int
	Visit2(n *N2, x int, t int) int
	Visit3(n *N3, x int, t int) int
}

type N0 struct {
	child Node
}

func (n *N0) Accept(v Visitor, x int, t int) int {
	return v.Visit0(n, x, t)
}

func new0() Node {
	return &N0{child: new1()}
}

type N1 struct {
	child Node
}

func (n *N1) Accept(v Visitor, x int, t int) int {
	return v.Visit1(n, x, t)
}

func new1() Node {
	return &N1{child: new2()}
}

type N2 struct {
	child Node
}

func (n *N2) Accept(v Visitor, x int, t int) int {
	return v.Visit2(n, x, t)
}

func new2() Node {
	return &N2{child: new3()}
}

type N3 struct {
	child Node
}

func (n *N3) Accept(v Visitor, x int, t int) int {
	return v.Visit3(n, x, t)
}

func new3() Node {
	return &N3{child: &Leaf{}}
}

type Leaf struct{}

func (n *Leaf) Accept(v Visitor, x int, t int) int {
	return x
}

type s_Node interface {
	Accept(v s_Visitor, x string, t int) string
}

type s_Visitor interface {
	Visit0(n *s_N0, x string, t int) string
	Visit1(n *s_N1, x string, t int) string
	Visit2(n *s_N2, x string, t int) string
	Visit3(n *s_N3, x string, t int) string
}

type s_N0 struct {
	child s_Node
}

func (n *s_N0) Accept(v s_Visitor, x string, t int) string {
	return v.Visit0(n, x, t)
}

func s_new0() s_Node {
	return &s_N0{child: s_new1()}
}

type s_N1 struct {
	child s_Node
}

func (n *s_N1) Accept(v s_Visitor, x string, t int) string {
	return v.Visit1(n, x, t)
}

func s_new1() s_Node {
	return &s_N1{child: s_new2()}
}

type s_N2 struct {
	child s_Node
}

func (n *s_N2) Accept(v s_Visitor, x string, t int) string {
	return v.Visit2(n, x, t)
}

func s_new2() s_Node {
	return &s_N2{child: s_new3()}
}

type s_N3 struct {
	child s_Node
}

func (n *s_N3) Accept(v s_Visitor, x string, t int) string {
	return v.Visit3(n, x, t)
}

func s_new3() s_Node {
	return &s_N3{child: &s_Leaf{}}
}

type s_Leaf struct{}

func (n *s_Leaf) Accept(v s_Visitor, x string, t int) string {
	return x
}
