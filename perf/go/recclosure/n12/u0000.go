package main

type Node0 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node0
	later func()
}

func (n *Node0) read(other *Node0, left int) int {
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
		other.read(&Node0{}, left-1)
	}
	return a0
}

func u0() {
	k := source(0)
	n := &Node0{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(1)
	m := &Node0{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(0, n.read(n, 2))
}

type s_Node0 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node0
	later func()
}

func (n *s_Node0) read(other *s_Node0, left int) string {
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
		other.read(&s_Node0{}, left-1)
	}
	return a0
}

func s_u0() {
	k := sourceString(0)
	n := &s_Node0{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(1)
	m := &s_Node0{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(0, n.read(n, 2))
}

type Node1 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node1
	later func()
}

func (n *Node1) read(other *Node1, left int) int {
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
		other.read(&Node1{}, left-1)
	}
	return a0
}

func u1() {
	k := source(2)
	n := &Node1{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(3)
	m := &Node1{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(1, n.read(n, 2))
}

type s_Node1 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node1
	later func()
}

func (n *s_Node1) read(other *s_Node1, left int) string {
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
		other.read(&s_Node1{}, left-1)
	}
	return a0
}

func s_u1() {
	k := sourceString(2)
	n := &s_Node1{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(3)
	m := &s_Node1{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(1, n.read(n, 2))
}

type Node2 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node2
	later func()
}

func (n *Node2) read(other *Node2, left int) int {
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
		other.read(&Node2{}, left-1)
	}
	return a0
}

func u2() {
	k := source(4)
	n := &Node2{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(5)
	m := &Node2{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(2, n.read(n, 2))
}

type s_Node2 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node2
	later func()
}

func (n *s_Node2) read(other *s_Node2, left int) string {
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
		other.read(&s_Node2{}, left-1)
	}
	return a0
}

func s_u2() {
	k := sourceString(4)
	n := &s_Node2{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(5)
	m := &s_Node2{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(2, n.read(n, 2))
}

type Node3 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node3
	later func()
}

func (n *Node3) read(other *Node3, left int) int {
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
		other.read(&Node3{}, left-1)
	}
	return a0
}

func u3() {
	k := source(6)
	n := &Node3{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(7)
	m := &Node3{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(3, n.read(n, 2))
}

type s_Node3 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node3
	later func()
}

func (n *s_Node3) read(other *s_Node3, left int) string {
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
		other.read(&s_Node3{}, left-1)
	}
	return a0
}

func s_u3() {
	k := sourceString(6)
	n := &s_Node3{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(7)
	m := &s_Node3{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(3, n.read(n, 2))
}

type Node4 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node4
	later func()
}

func (n *Node4) read(other *Node4, left int) int {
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
		other.read(&Node4{}, left-1)
	}
	return a0
}

func u4() {
	k := source(8)
	n := &Node4{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(9)
	m := &Node4{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(4, n.read(n, 2))
}

type s_Node4 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node4
	later func()
}

func (n *s_Node4) read(other *s_Node4, left int) string {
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
		other.read(&s_Node4{}, left-1)
	}
	return a0
}

func s_u4() {
	k := sourceString(8)
	n := &s_Node4{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(9)
	m := &s_Node4{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(4, n.read(n, 2))
}
