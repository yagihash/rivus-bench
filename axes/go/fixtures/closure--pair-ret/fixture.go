package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--pair-ret: for each type a flow function and its control, which differs from it in one line.

func mkInt() (func(int), func() int) {rt.P("fixture.go:7:6 mkInt")
	var v int
	set := func(x int) {rt.P("fixture.go:9:9 func-lit")
		v = x
	}
	get := func() int {rt.P("fixture.go:12:9 func-lit")
		return v
	}
	return set, get
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	set, get := mkInt()
	set2, get2 := mkInt()
	_, _ = get, get2
	set(source())
	set2(20)
	sink(get())
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	set, get := mkInt()
	set2, get2 := mkInt()
	_, _ = get, get2
	set(source())
	set2(20)
	sink(get2())
}

func mkString() (func(string), func() string) {rt.P("fixture.go:36:6 mkString")
	var v string
	set := func(x string) {rt.P("fixture.go:38:9 func-lit")
		v = x
	}
	get := func() string {rt.P("fixture.go:41:9 func-lit")
		return v
	}
	return set, get
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	set, get := mkString()
	set2, get2 := mkString()
	_, _ = get, get2
	set(sourceString())
	set2("c20")
	sinkString(get())
}

func ctrl_string() {rt.P("fixture.go:56:6 ctrl_string")
	set, get := mkString()
	set2, get2 := mkString()
	_, _ = get, get2
	set(sourceString())
	set2("c20")
	sinkString(get2())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
