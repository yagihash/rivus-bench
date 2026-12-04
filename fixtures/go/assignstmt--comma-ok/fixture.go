package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// v, ok = x forms: a map index, a type assertion and a receive give a second value, and
// the single-value forms of the first two would panic or, for the map, give the zero value.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	m := map[string]int{}
	if rt.D() {
		m["k"] = 5
	}
	v, ok := m["k"]
	rt.T(10 + v)
	if ok {
		rt.T(2)
	}
	var iface interface{} = "s"
	if rt.D() {
		iface = 7
	}
	n, isInt := iface.(int)
	rt.T(10 + n)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 8
	}
	close(ch)
	r, open := <-ch
	rt.T(10 + r)
	if isInt && open {
		rt.T(3)
	}
}
