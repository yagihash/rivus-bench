package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick_flow_param_result__go(a, b int, rest ...int) (r int) {rt.P("fixture.go:15:6 flowPick_flow_param_result__go")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:24:6 ctxGoE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__go(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__go(x, y, z)
	}
	ctxRes <- r
}

func flow_param_result__go() {rt.P("fixture.go:35:6 flow_param_result__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowPick_flow_param_result__chan(a, b int, rest ...int) (r int) {rt.P("fixture.go:43:6 flowPick_flow_param_result__chan")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:52:6 ctxChanE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__chan(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__chan(x, y, z)
	}
	ctxCh <- r
}

func flow_param_result__chan() {rt.P("fixture.go:63:6 flow_param_result__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowPick_flow_param_result__wg(a, b int, rest ...int) (r int) {rt.P("fixture.go:71:6 flowPick_flow_param_result__wg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:80:6 ctxWgE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__wg(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__wg(x, y, z)
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_param_result__wg() {rt.P("fixture.go:92:6 flow_param_result__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowPick_ctrl_1__go(a, b int, rest ...int) (r int) {rt.P("fixture.go:103:6 flowPick_ctrl_1__go")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:112:6 ctxGoC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__go(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__go(x, y, z)
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:123:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowPick_ctrl_1__chan(a, b int, rest ...int) (r int) {rt.P("fixture.go:131:6 flowPick_ctrl_1__chan")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:140:6 ctxChanC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__chan(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__chan(x, y, z)
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:151:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowPick_ctrl_1__wg(a, b int, rest ...int) (r int) {rt.P("fixture.go:159:6 flowPick_ctrl_1__wg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:168:6 ctxWgC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__wg(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__wg(x, y, z)
	}
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:180:6 ctrl_1__wg")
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
	"flow_param_result__go": flow_param_result__go,
	"flow_param_result__chan": flow_param_result__chan,
	"flow_param_result__wg": flow_param_result__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
