package main

import (
	"errors"
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// defer--named-err: for each type a flow function and its control, which differs from it in one line.

func decInt(err error) int {rt.P("fixture.go:12:6 decInt")
	var out int
	fmt.Sscanf(err.Error(), "bad: %v", &out)
	return out
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	run := func() (err error) {rt.P("fixture.go:19:9 func-lit")
		a, b := source(), 20
		_, _ = a, b
		defer func() {rt.P("fixture.go:22:9 func-lit")
			sink(decInt(err))
		}()
		return errors.New("bad: " + fmt.Sprint(a))
	}
	_ = run()
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	run := func() (err error) {rt.P("fixture.go:31:9 func-lit")
		a, b := source(), 20
		_, _ = a, b
		defer func() {rt.P("fixture.go:34:9 func-lit")
			sink(decInt(err))
		}()
		return errors.New("bad: " + fmt.Sprint(b))
	}
	_ = run()
}

func decString(err error) string {rt.P("fixture.go:42:6 decString")
	var out string
	fmt.Sscanf(err.Error(), "bad: %v", &out)
	return out
}

func flow_string() {rt.P("fixture.go:48:6 flow_string")
	run := func() (err error) {rt.P("fixture.go:49:9 func-lit")
		a, b := sourceString(), "c20"
		_, _ = a, b
		defer func() {rt.P("fixture.go:52:9 func-lit")
			sinkString(decString(err))
		}()
		return errors.New("bad: " + fmt.Sprint(a))
	}
	_ = run()
}

func ctrl_string() {rt.P("fixture.go:60:6 ctrl_string")
	run := func() (err error) {rt.P("fixture.go:61:9 func-lit")
		a, b := sourceString(), "c20"
		_, _ = a, b
		defer func() {rt.P("fixture.go:64:9 func-lit")
			sinkString(decString(err))
		}()
		return errors.New("bad: " + fmt.Sprint(b))
	}
	_ = run()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
