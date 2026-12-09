package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_value_first__go(a, b int) int {rt.P("fixture.go:15:6 flowPickflow_value_first__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:22:6 ctxGoE")
	f := flowPickflow_value_first__go
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	ctxRes <- r
}

func flow_value_first__go() {rt.P("fixture.go:32:6 flow_value_first__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowPickflow_value_first__chan(a, b int) int {rt.P("fixture.go:40:6 flowPickflow_value_first__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:47:6 ctxChanE")
	f := flowPickflow_value_first__chan
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	ctxCh <- r
}

func flow_value_first__chan() {rt.P("fixture.go:57:6 flow_value_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowPickflow_value_first__wg(a, b int) int {rt.P("fixture.go:65:6 flowPickflow_value_first__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:72:6 ctxWgE")
	f := flowPickflow_value_first__wg
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_value_first__wg() {rt.P("fixture.go:83:6 flow_value_first__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowPickctrl_1__go(a, b int) int {rt.P("fixture.go:94:6 flowPickctrl_1__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:101:6 ctxGoC")
	f := flowPickctrl_1__go
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:111:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowPickctrl_1__chan(a, b int) int {rt.P("fixture.go:119:6 flowPickctrl_1__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:126:6 ctxChanC")
	f := flowPickctrl_1__chan
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:136:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowPickctrl_1__wg(a, b int) int {rt.P("fixture.go:144:6 flowPickctrl_1__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:151:6 ctxWgC")
	f := flowPickctrl_1__wg
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:162:6 ctrl_1__wg")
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
	"flow_value_first__go": flow_value_first__go,
	"flow_value_first__chan": flow_value_first__chan,
	"flow_value_first__wg": flow_value_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
