package main

import (
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	up := func(r rune) rune {rt.P("fixture.go:11:8 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return r + 1
		}
		rt.T(12)
		return r
	}
	s := strings.Map(up, "ab")
	rt.T(2)
	_ = s
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_callback() {rt.P("fixture.go:27:6 flow_map_callback")
	x := source()
	u := 20
	_ = u
	c := byte(x & 63)
	s := string([]byte{c})
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:33:19 func-lit")
		return r + 1
	}, s)
	r := int(m[0])
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:40:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	c := byte(x & 63)
	s := string([]byte{c})
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:46:19 func-lit")
		return r + 1
	}, s)
	r := int(m[0])
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_map_callback": flow_map_callback,
	"ctrl_1": ctrl_1,
}
