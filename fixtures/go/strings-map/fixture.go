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

func flow_map_callback_str(v int) string {rt.P("fixture.go:27:6 flow_map_callback_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_out(m string) int {rt.P("fixture.go:38:6 flow_map_callback_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback() {rt.P("fixture.go:47:6 flow_map_callback")
	x := source()
	u := 20
	_ = u
	s := flow_map_callback_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:52:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_out(m)
	sink(r)
}

func flow_map_callback_string_str(v string) string {rt.P("fixture.go:59:6 flow_map_callback_string_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string_out(m string) string {rt.P("fixture.go:70:6 flow_map_callback_string_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func flow_map_callback_string() {rt.P("fixture.go:79:6 flow_map_callback_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := flow_map_callback_string_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:84:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string_out(m)
	sinkString(r)
}

func ctrl_1_str(v int) string {rt.P("fixture.go:91:6 ctrl_1_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1_out(m string) int {rt.P("fixture.go:102:6 ctrl_1_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1() {rt.P("fixture.go:111:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := ctrl_1_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:116:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1_out(m)
	sink(r)
}

func ctrl_2_str(v string) string {rt.P("fixture.go:123:6 ctrl_2_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2_out(m string) string {rt.P("fixture.go:134:6 ctrl_2_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctrl_2() {rt.P("fixture.go:143:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := ctrl_2_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:148:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2_out(m)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_map_callback": flow_map_callback,
	"flow_map_callback_string": flow_map_callback_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
