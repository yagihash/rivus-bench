package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// branch--fail-ok: for each type a flow function and its control, which differs from it in one line.

func fetchInt(v int, ok bool) (int, error) {rt.P("fixture.go:11:6 fetchInt")
	if ok {
		return v, nil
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
	v, k := source(), 20
	_, err := passInt(v, false)
	r1, _ := passInt(k, true)
	r2, _ := passInt(v, true)
	_, _, _ = r1, r2, err
	sink(r2)
}

func ctrl_int() {rt.P("fixture.go:41:6 ctrl_int")
	v, k := source(), 20
	_, err := passInt(v, false)
	r1, _ := passInt(k, true)
	r2, _ := passInt(v, true)
	_, _, _ = r1, r2, err
	sink(r1)
}

func fetchString(v string, ok bool) (string, error) {rt.P("fixture.go:50:6 fetchString")
	if ok {
		return v, nil
	}
	return "c20", fmt.Errorf("bad: %v", v)
}

func passString(v string, ok bool) (string, error) {rt.P("fixture.go:57:6 passString")
	r, err := fetchString(v, ok)
	if err != nil {
		return r, err
	}
	return r, nil
}

func decString(err error) string {rt.P("fixture.go:65:6 decString")
	var out string
	fmt.Sscanf(err.Error(), "bad: %v", &out)
	return out
}

func flow_string() {rt.P("fixture.go:71:6 flow_string")
	v, k := sourceString(), "c20"
	_, err := passString(v, false)
	r1, _ := passString(k, true)
	r2, _ := passString(v, true)
	_, _, _ = r1, r2, err
	sinkString(r2)
}

func ctrl_string() {rt.P("fixture.go:80:6 ctrl_string")
	v, k := sourceString(), "c20"
	_, err := passString(v, false)
	r1, _ := passString(k, true)
	r2, _ := passString(v, true)
	_, _, _ = r1, r2, err
	sinkString(r1)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
