package main

type Node10 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node10
	later func()
}

func (n *Node10) read(other *Node10, left int) int {
	a0 := n.a0
	a1 := n.a1
	a2 := n.a2
	a3 := n.a3
	nx := n.next
	other.later = func() {
		other.a0 = a0
		other.a1 = a1
		other.a2 = a2
		other.a3 = a3
		n.next = nx
	}
	if left > 0 {
		other.read(&Node10{}, left-1)
	}
	return a0
}

func u10() {
	k := source(20)
	n := &Node10{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(21)
	m := &Node10{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(10, n.read(n, 2))
}

type s_Node10 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node10
	later func()
}

func (n *s_Node10) read(other *s_Node10, left int) string {
	a0 := n.a0
	a1 := n.a1
	a2 := n.a2
	a3 := n.a3
	nx := n.next
	other.later = func() {
		other.a0 = a0
		other.a1 = a1
		other.a2 = a2
		other.a3 = a3
		n.next = nx
	}
	if left > 0 {
		other.read(&s_Node10{}, left-1)
	}
	return a0
}

func s_u10() {
	k := sourceString(20)
	n := &s_Node10{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(21)
	m := &s_Node10{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(10, n.read(n, 2))
}

type Node11 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node11
	later func()
}

func (n *Node11) read(other *Node11, left int) int {
	a0 := n.a0
	a1 := n.a1
	a2 := n.a2
	a3 := n.a3
	nx := n.next
	other.later = func() {
		other.a0 = a0
		other.a1 = a1
		other.a2 = a2
		other.a3 = a3
		n.next = nx
	}
	if left > 0 {
		other.read(&Node11{}, left-1)
	}
	return a0
}

func u11() {
	k := source(22)
	n := &Node11{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(23)
	m := &Node11{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(11, n.read(n, 2))
}

type s_Node11 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node11
	later func()
}

func (n *s_Node11) read(other *s_Node11, left int) string {
	a0 := n.a0
	a1 := n.a1
	a2 := n.a2
	a3 := n.a3
	nx := n.next
	other.later = func() {
		other.a0 = a0
		other.a1 = a1
		other.a2 = a2
		other.a3 = a3
		n.next = nx
	}
	if left > 0 {
		other.read(&s_Node11{}, left-1)
	}
	return a0
}

func s_u11() {
	k := sourceString(22)
	n := &s_Node11{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(23)
	m := &s_Node11{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(11, n.read(n, 2))
}
