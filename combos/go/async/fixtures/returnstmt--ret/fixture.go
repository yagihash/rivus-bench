package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_return_named__go(a, b int) (r int) {rt.P("fixture.go:15:6 flowPickflow_return_named__go")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:23:6 ctxGoE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__go(x, y)
	ctxRes <- r
}

func flow_return_named__go() {rt.P("fixture.go:32:6 flow_return_named__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowPickflow_return_named__chan(a, b int) (r int) {rt.P("fixture.go:40:6 flowPickflow_return_named__chan")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:48:6 ctxChanE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__chan(x, y)
	ctxCh <- r
}

func flow_return_named__chan() {rt.P("fixture.go:57:6 flow_return_named__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowPickflow_return_named__wg(a, b int) (r int) {rt.P("fixture.go:65:6 flowPickflow_return_named__wg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:73:6 ctxWgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__wg(x, y)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_return_named__wg() {rt.P("fixture.go:83:6 flow_return_named__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowPickctrl_1__go(a, b int) (r int) {rt.P("fixture.go:94:6 flowPickctrl_1__go")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:102:6 ctxGoC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__go(x, y)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:111:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowPickctrl_1__chan(a, b int) (r int) {rt.P("fixture.go:119:6 flowPickctrl_1__chan")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:127:6 ctxChanC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__chan(x, y)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:136:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowPickctrl_1__wg(a, b int) (r int) {rt.P("fixture.go:144:6 flowPickctrl_1__wg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:152:6 ctxWgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__wg(x, y)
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
	"flow_return_named__go": flow_return_named__go,
	"flow_return_named__chan": flow_return_named__chan,
	"flow_return_named__wg": flow_return_named__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
