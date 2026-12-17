package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// branch--fail-lib: for each type a flow function and its control, which differs from it in one line.

func fetchInt(v int, ok bool) (int, error) {rt.P("fixture.go:11:6 fetchInt")
	if ok {
		return 30, nil
	}
	return 20, fmt.Errorf("bad: %v", v)
}

func passInt(v int, ok bool) (int, error) {rt.P("fixture.go:18:6 passInt")
	r, err := fetchInt(v, ok)
	if err != nil {
		return r, err
	}
	return r, nil
}

func decInt(err error) int {rt.P("fixture.go:26:6 decInt")
	var out int
	fmt.Sscanf(err.Error(), "bad: %v", &out)
	return out
}

func flow_int() {rt.P("fixture.go:32:6 flow_int")
	v := source()
	_, err := passInt(v, false)
	r, _ := passInt(v, true)
	_, _ = r, err
	sink(decInt(err))
}

func ctrl_int() {rt.P("fixture.go:40:6 ctrl_int")
	v := source()
	_, err := passInt(v, false)
	r, _ := passInt(v, true)
	_, _ = r, err
	sink(r)
}

func fetchString(v string, ok bool) (string, error) {rt.P("fixture.go:48:6 fetchString")
	if ok {
		return "c30", nil
	}
	return "c20", fmt.Errorf("bad: %v", v)
}

func passString(v string, ok bool) (string, error) {rt.P("fixture.go:55:6 passString")
	r, err := fetchString(v, ok)
	if err != nil {
		return r, err
	}
	return r, nil
}

func decString(err error) string {rt.P("fixture.go:63:6 decString")
	var out string
	fmt.Sscanf(err.Error(), "bad: %v", &out)
	return out
}

func flow_string() {rt.P("fixture.go:69:6 flow_string")
	v := sourceString()
	_, err := passString(v, false)
	r, _ := passString(v, true)
	_, _ = r, err
	sinkString(decString(err))
}

func ctrl_string() {rt.P("fixture.go:77:6 ctrl_string")
	v := sourceString()
	_, err := passString(v, false)
	r, _ := passString(v, true)
	_, _ = r, err
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
