package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The initializer of a package-level var is called by the package initialization, before
// main (before the driver calls fixture), and its marks come first.
var a = initA()

func initA() int {rt.P("fixture.go:9:6 initA")
	rt.T(1)
	return 1
}

func fixture() {rt.P("fixture.go:14:6 fixture")
	rt.T(2)
	if rt.D() {
		rt.T(10 + a)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

var arg_flow_package_call_init int = source()
var pkg_flow_package_call_init int = max(arg_flow_package_call_init, arg_flow_package_call_init)

func flow_package_call_init() {rt.P("fixture.go:27:6 flow_package_call_init")
	u := 20
	_ = u
	r := pkg_flow_package_call_init
	sink(r)
}

var arg_flow_package_call_init_string string = sourceString()
var pkg_flow_package_call_init_string string = max(arg_flow_package_call_init_string, arg_flow_package_call_init_string)

func flow_package_call_init_string() {rt.P("fixture.go:37:6 flow_package_call_init_string")
	u := "c20"
	_ = u
	r := pkg_flow_package_call_init_string
	sinkString(r)
}

var arg_ctrl_1 int = 10
var pkg_ctrl_1 int = max(arg_ctrl_1, arg_ctrl_1)

func ctrl_1() {rt.P("fixture.go:47:6 ctrl_1")
	u := source()
	_ = u
	r := pkg_ctrl_1
	sink(r)
}

var arg_ctrl_2 string = "c10"
var pkg_ctrl_2 string = max(arg_ctrl_2, arg_ctrl_2)

func ctrl_2() {rt.P("fixture.go:57:6 ctrl_2")
	u := sourceString()
	_ = u
	r := pkg_ctrl_2
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_package_call_init": flow_package_call_init,
	"flow_package_call_init_string": flow_package_call_init_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
