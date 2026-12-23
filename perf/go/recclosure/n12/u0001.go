package main

type Node5 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node5
	later func()
}

func (n *Node5) read(other *Node5, left int) int {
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
		other.read(&Node5{}, left-1)
	}
	return a0
}

func u5() {
	k := source(10)
	n := &Node5{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(11)
	m := &Node5{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(5, n.read(n, 2))
}

type s_Node5 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node5
	later func()
}

func (n *s_Node5) read(other *s_Node5, left int) string {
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
		other.read(&s_Node5{}, left-1)
	}
	return a0
}

func s_u5() {
	k := sourceString(10)
	n := &s_Node5{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(11)
	m := &s_Node5{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(5, n.read(n, 2))
}

type Node6 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node6
	later func()
}

func (n *Node6) read(other *Node6, left int) int {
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
		other.read(&Node6{}, left-1)
	}
	return a0
}

func u6() {
	k := source(12)
	n := &Node6{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(13)
	m := &Node6{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(6, n.read(n, 2))
}

type s_Node6 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node6
	later func()
}

func (n *s_Node6) read(other *s_Node6, left int) string {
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
		other.read(&s_Node6{}, left-1)
	}
	return a0
}

func s_u6() {
	k := sourceString(12)
	n := &s_Node6{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(13)
	m := &s_Node6{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(6, n.read(n, 2))
}

type Node7 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node7
	later func()
}

func (n *Node7) read(other *Node7, left int) int {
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
		other.read(&Node7{}, left-1)
	}
	return a0
}

func u7() {
	k := source(14)
	n := &Node7{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(15)
	m := &Node7{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(7, n.read(n, 2))
}

type s_Node7 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node7
	later func()
}

func (n *s_Node7) read(other *s_Node7, left int) string {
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
		other.read(&s_Node7{}, left-1)
	}
	return a0
}

func s_u7() {
	k := sourceString(14)
	n := &s_Node7{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(15)
	m := &s_Node7{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(7, n.read(n, 2))
}

type Node8 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node8
	later func()
}

func (n *Node8) read(other *Node8, left int) int {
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
		other.read(&Node8{}, left-1)
	}
	return a0
}

func u8() {
	k := source(16)
	n := &Node8{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(17)
	m := &Node8{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(8, n.read(n, 2))
}

type s_Node8 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node8
	later func()
}

func (n *s_Node8) read(other *s_Node8, left int) string {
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
		other.read(&s_Node8{}, left-1)
	}
	return a0
}

func s_u8() {
	k := sourceString(16)
	n := &s_Node8{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(17)
	m := &s_Node8{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(8, n.read(n, 2))
}

type Node9 struct {
	a0    int
	a1    int
	a2    int
	a3    int
	next  *Node9
	later func()
}

func (n *Node9) read(other *Node9, left int) int {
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
		other.read(&Node9{}, left-1)
	}
	return a0
}

func u9() {
	k := source(18)
	n := &Node9{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := source(19)
	m := &Node9{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sink(9, n.read(n, 2))
}

type s_Node9 struct {
	a0    string
	a1    string
	a2    string
	a3    string
	next  *s_Node9
	later func()
}

func (n *s_Node9) read(other *s_Node9, left int) string {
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
		other.read(&s_Node9{}, left-1)
	}
	return a0
}

func s_u9() {
	k := sourceString(18)
	n := &s_Node9{}
	n.a0 = k
	n.a1 = k
	n.a2 = k
	n.a3 = k
	j := sourceString(19)
	m := &s_Node9{}
	m.a0 = j
	m.a1 = j
	m.a2 = j
	m.a3 = j
	n.next = m
	sinkString(9, n.read(n, 2))
}
