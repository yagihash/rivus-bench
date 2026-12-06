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

func flowHiflow_builtin_append() int {rt.P("fixture.go:76:6 flowHiflow_builtin_append")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append() {rt.P("fixture.go:87:6 flow_builtin_append")
	a := source()
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append()
	lo := min(top, c)
	sink(hi + lo)
}

func flowHiflow_builtin_max() int {rt.P("fixture.go:102:6 flowHiflow_builtin_max")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_max() {rt.P("fixture.go:113:6 flow_builtin_max")
	a := 10
	b := source()
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_max()
	lo := min(top, c)
	sink(hi + lo)
}

func flowHiflow_builtin_min() int {rt.P("fixture.go:128:6 flowHiflow_builtin_min")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_min() {rt.P("fixture.go:139:6 flow_builtin_min")
	a := 10
	b := 20
	c := source()
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_min()
	lo := min(top, c)
	sink(hi + lo)
}

func flowHiflow_builtin_append_string() string {rt.P("fixture.go:154:6 flowHiflow_builtin_append_string")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append_string() {rt.P("fixture.go:165:6 flow_builtin_append_string")
	a := sourceString()
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHiflow_builtin_max_string() string {rt.P("fixture.go:180:6 flowHiflow_builtin_max_string")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_max_string() {rt.P("fixture.go:191:6 flow_builtin_max_string")
	a := "c10"
	b := sourceString()
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_max_string()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHiflow_builtin_min_string() string {rt.P("fixture.go:206:6 flowHiflow_builtin_min_string")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_min_string() {rt.P("fixture.go:217:6 flow_builtin_min_string")
	a := "c10"
	b := "c20"
	c := sourceString()
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_min_string()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHictrl_1() int {rt.P("fixture.go:232:6 flowHictrl_1")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1() {rt.P("fixture.go:243:6 ctrl_1")
	a := 10
	b := 20
	c := 50
	u := source()
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1()
	lo := min(top, c)
	sink(hi + lo)
}

func flowHictrl_2() string {rt.P("fixture.go:258:6 flowHictrl_2")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_2() {rt.P("fixture.go:269:6 ctrl_2")
	a := "c10"
	b := "c20"
	c := "c50"
	u := sourceString()
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2()
	lo := min(top, c)
	sinkString(hi + lo)
}

var flowVariants = map[string]func(){
	"flow_builtin_append": flow_builtin_append,
	"flow_builtin_max": flow_builtin_max,
	"flow_builtin_min": flow_builtin_min,
	"flow_builtin_append_string": flow_builtin_append_string,
	"flow_builtin_max_string": flow_builtin_max_string,
	"flow_builtin_min_string": flow_builtin_min_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
