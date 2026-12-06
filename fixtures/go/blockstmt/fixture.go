package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A block is a scope: the inner x hides the outer one until the block ends.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x := 1
	{
		x := 2
		rt.T(10 + x)
		if rt.D() {
			x = 3
		}
		rt.T(10 + x)
	}
	rt.T(10 + x)
	{
		x++
	}
	rt.T(10 + x)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_block_outer() {rt.P("fixture.go:26:6 flow_block_outer")
	x := source()
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	sink(x)
}

func flow_block_write() {rt.P("fixture.go:40:6 flow_block_write")
	x := 10
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = source()
		}
	}
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:54:6 ctrl_1")
	x := 10
	{
		x := source()
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_block_outer": flow_block_outer,
	"flow_block_write": flow_block_write,
	"ctrl_1": ctrl_1,
}
