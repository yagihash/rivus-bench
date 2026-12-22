package main

type Part interface {
	Each(f func(Part))
	Walk(x int) int
}

type K0 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K0) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K0) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(0)
	sink(0, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K0) link(parts []Part) {
	k.left = parts[1]
	k.right = parts[2]
}

type K1 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K1) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K1) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 11
	sink(1, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K1) link(parts []Part) {
	k.parent = parts[0]
}

type K2 struct {
	left   Part
	right  Part
	parent Part
	done   bool
	spare  int
	own    int
}

func (k *K2) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K2) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	k.spare = source(1)
	r := x + 12
	sink(2, k.own)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K2) link(parts []Part) {
	k.parent = parts[0]
}

type s_Part interface {
	Each(f func(s_Part))
	Walk(x string) string
}

type s_K0 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K0) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K0) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(0)
	sinkString(0, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K0) link(parts []s_Part) {
	k.left = parts[1]
	k.right = parts[2]
}

type s_K1 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K1) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K1) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "11"
	sinkString(1, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K1) link(parts []s_Part) {
	k.parent = parts[0]
}

type s_K2 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
	spare  string
	own    string
}

func (k *s_K2) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K2) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	k.spare = sourceString(1)
	r := x + "12"
	sinkString(2, k.own)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K2) link(parts []s_Part) {
	k.parent = parts[0]
}
