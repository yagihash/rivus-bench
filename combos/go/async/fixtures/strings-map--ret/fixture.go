package main

import (
	"strings"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_callback__go_str(v int) string {rt.P("fixture.go:16:6 flow_map_callback__go_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__go_out(m string) int {rt.P("fixture.go:27:6 flow_map_callback__go_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:36:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__go_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:41:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__go_out(m)
	ctxRes <- r
}

func flow_map_callback__go() {rt.P("fixture.go:48:6 flow_map_callback__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_map_callback__chan_str(v int) string {rt.P("fixture.go:56:6 flow_map_callback__chan_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__chan_out(m string) int {rt.P("fixture.go:67:6 flow_map_callback__chan_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:76:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__chan_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:81:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__chan_out(m)
	ctxCh <- r
}

func flow_map_callback__chan() {rt.P("fixture.go:88:6 flow_map_callback__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_map_callback__wg_str(v int) string {rt.P("fixture.go:96:6 flow_map_callback__wg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__wg_out(m string) int {rt.P("fixture.go:107:6 flow_map_callback__wg_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:116:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__wg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:121:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__wg_out(m)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_map_callback__wg() {rt.P("fixture.go:129:6 flow_map_callback__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_str(v int) string {rt.P("fixture.go:140:6 ctrl_1__go_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__go_out(m string) int {rt.P("fixture.go:151:6 ctrl_1__go_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:160:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__go_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:165:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__go_out(m)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:172:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_str(v int) string {rt.P("fixture.go:180:6 ctrl_1__chan_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__chan_out(m string) int {rt.P("fixture.go:191:6 ctrl_1__chan_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:200:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__chan_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:205:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__chan_out(m)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:212:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_str(v int) string {rt.P("fixture.go:220:6 ctrl_1__wg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__wg_out(m string) int {rt.P("fixture.go:231:6 ctrl_1__wg_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:240:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__wg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:245:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__wg_out(m)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:253:6 ctrl_1__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_map_callback__go": flow_map_callback__go,
	"flow_map_callback__chan": flow_map_callback__chan,
	"flow_map_callback__wg": flow_map_callback__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
