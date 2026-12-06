package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// = stores into an existing variable; a store through a pointer changes the variable it points to.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x := 0
	x = 1
	if rt.D() {
		x = 2
	}
	rt.T(10 + x)
	p := &x
	*p = 3
	rt.T(10 + x)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_assign_keep() {rt.P("fixture.go:21:6 flow_assign_keep")
	x := source()
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_copy() {rt.P("fixture.go:37:6 flow_assign_copy")
	x := 10
	y := source()
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_pointer() {rt.P("fixture.go:53:6 flow_assign_pointer")
	x := 10
	y := 20
	z := source()
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_copy_string() {rt.P("fixture.go:69:6 flow_assign_copy_string")
	x := "c10"
	y := sourceString()
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func flow_assign_keep_string() {rt.P("fixture.go:85:6 flow_assign_keep_string")
	x := sourceString()
	y := "c20"
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func flow_assign_pointer_string() {rt.P("fixture.go:101:6 flow_assign_pointer_string")
	x := "c10"
	y := "c20"
	z := sourceString()
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:117:6 ctrl_1")
	x := 10
	y := 20
	z := 30
	u := source()
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:133:6 ctrl_2")
	x := "c10"
	y := "c20"
	z := "c30"
	u := sourceString()
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_assign_keep": flow_assign_keep,
	"flow_assign_copy": flow_assign_copy,
	"flow_assign_pointer": flow_assign_pointer,
	"flow_assign_copy_string": flow_assign_copy_string,
	"flow_assign_keep_string": flow_assign_keep_string,
	"flow_assign_pointer_string": flow_assign_pointer_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
