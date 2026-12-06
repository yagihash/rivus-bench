package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type T struct {
	n int
}

func (t T) Get() int {rt.P("fixture.go:9:12 T.Get")
	rt.T(5)
	return t.n
}

func (t *T) Inc() {rt.P("fixture.go:14:13 T.Inc")
	rt.T(6)
	t.n++
}

type Shape interface {
	Area() int
}

type Sq struct{}

func (Sq) Area() int {rt.P("fixture.go:25:11 Sq.Area")
	rt.T(7)
	return 4
}

type Circle struct{}

func (Circle) Area() int {rt.P("fixture.go:32:15 Circle.Area")
	rt.T(8)
	return 3
}

type MyInt int

func one(n int) int {rt.P("fixture.go:39:6 one")
	rt.T(10)
	return n
}

func two(n int) int {rt.P("fixture.go:44:6 two")
	rt.T(11)
	return n + 1
}

func sum(xs ...int) int {rt.P("fixture.go:49:6 sum")
	rt.T(12)
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

func fixture() {rt.P("fixture.go:58:6 fixture")
	rt.T(1)
	// The builtins are calls too, and not calls of any function of the fixture.
	s := make([]int, 0, 2)
	s = append(s, 1)
	if rt.D() {
		s = append(s, 2, 3)
	}
	t := make([]int, 1)
	k := copy(t, s)
	rt.T(10 + len(s))
	rt.T(10 + k)
	rt.T(10 + cap(t))
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_builtin_append() {rt.P("fixture.go:76:6 flow_builtin_append")
	a := source()
	b := 20
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	m := max(t[0], b)
	sink(m)
}

func flow_builtin_max() {rt.P("fixture.go:88:6 flow_builtin_max")
	a := 10
	b := source()
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	m := max(t[0], b)
	sink(m)
}

func flow_builtin_append_string() {rt.P("fixture.go:100:6 flow_builtin_append_string")
	a := sourceString()
	b := "c20"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	m := max(t[0], b)
	sinkString(m)
}

func flow_builtin_max_string() {rt.P("fixture.go:112:6 flow_builtin_max_string")
	a := "c10"
	b := sourceString()
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	m := max(t[0], b)
	sinkString(m)
}

func ctrl_1() {rt.P("fixture.go:124:6 ctrl_1")
	a := 10
	b := 20
	u := source()
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	m := max(t[0], b)
	sink(m)
}

func ctrl_2() {rt.P("fixture.go:136:6 ctrl_2")
	a := "c10"
	b := "c20"
	u := sourceString()
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	m := max(t[0], b)
	sinkString(m)
}

var flowVariants = map[string]func(){
	"flow_builtin_append": flow_builtin_append,
	"flow_builtin_max": flow_builtin_max,
	"flow_builtin_append_string": flow_builtin_append_string,
	"flow_builtin_max_string": flow_builtin_max_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
