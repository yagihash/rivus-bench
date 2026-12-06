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

func flow_block_outer_string() {rt.P("fixture.go:54:6 flow_block_outer_string")
	x := sourceString()
	{
		x := "c20"
		_ = x
	}
	{
		if rt.D() {
			x = "c30"
		}
	}
	sinkString(x)
}

func flow_block_write_string() {rt.P("fixture.go:68:6 flow_block_write_string")
	x := "c10"
	{
		x := "c20"
		_ = x
	}
	{
		if rt.D() {
			x = sourceString()
		}
	}
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:82:6 ctrl_1")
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

func ctrl_2() {rt.P("fixture.go:96:6 ctrl_2")
	x := "c10"
	{
		x := sourceString()
		_ = x
	}
	{
		if rt.D() {
			x = "c30"
		}
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_block_outer": flow_block_outer,
	"flow_block_write": flow_block_write,
	"flow_block_outer_string": flow_block_outer_string,
	"flow_block_write_string": flow_block_write_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
