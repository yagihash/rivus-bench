package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	n := 0
	for {
		rt.T(2)
		if n >= 2 || rt.D() {
			rt.T(3)
			break
		}
		rt.T(4)
		n++
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_body() {rt.P("fixture.go:22:6 flow_body")
	n := 30 & 3
	r := 20
	a := source()
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_skipped() {rt.P("fixture.go:39:6 flow_skipped")
	n := 30 & 3
	r := source()
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_count() {rt.P("fixture.go:56:6 flow_count")
	n := source() & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:73:6 ctrl_1")
	n := 30 & 3
	r := 20
	a := 10
	u := source()
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_body": flow_body,
	"flow_skipped": flow_skipped,
	"flow_count": flow_count,
	"ctrl_1": ctrl_1,
}
