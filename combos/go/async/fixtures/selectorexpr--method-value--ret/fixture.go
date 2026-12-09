package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_bound_receiver__go struct{ base int }

func (a flowAcc_flow_bound_receiver__go) add(n int) int {rt.P("fixture.go:17:42 flowAcc_flow_bound_receiver__go.add")
	return a.base + n
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:21:6 ctxGoE")
	acc := flowAcc_flow_bound_receiver__go{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	ctxRes <- r
}

func flow_bound_receiver__go() {rt.P("fixture.go:30:6 flow_bound_receiver__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__chan struct{ base int }

func (a flowAcc_flow_bound_receiver__chan) add(n int) int {rt.P("fixture.go:40:44 flowAcc_flow_bound_receiver__chan.add")
	return a.base + n
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:44:6 ctxChanE")
	acc := flowAcc_flow_bound_receiver__chan{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	ctxCh <- r
}

func flow_bound_receiver__chan() {rt.P("fixture.go:53:6 flow_bound_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__wg struct{ base int }

func (a flowAcc_flow_bound_receiver__wg) add(n int) int {rt.P("fixture.go:63:42 flowAcc_flow_bound_receiver__wg.add")
	return a.base + n
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:67:6 ctxWgE")
	acc := flowAcc_flow_bound_receiver__wg{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_bound_receiver__wg() {rt.P("fixture.go:77:6 flow_bound_receiver__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowAcc_ctrl_1__go struct{ base int }

func (a flowAcc_ctrl_1__go) add(n int) int {rt.P("fixture.go:90:29 flowAcc_ctrl_1__go.add")
	return a.base + n
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:94:6 ctxGoC")
	acc := flowAcc_ctrl_1__go{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:103:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowAcc_ctrl_1__chan struct{ base int }

func (a flowAcc_ctrl_1__chan) add(n int) int {rt.P("fixture.go:113:31 flowAcc_ctrl_1__chan.add")
	return a.base + n
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:117:6 ctxChanC")
	acc := flowAcc_ctrl_1__chan{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:126:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowAcc_ctrl_1__wg struct{ base int }

func (a flowAcc_ctrl_1__wg) add(n int) int {rt.P("fixture.go:136:29 flowAcc_ctrl_1__wg.add")
	return a.base + n
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:140:6 ctxWgC")
	acc := flowAcc_ctrl_1__wg{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:150:6 ctrl_1__wg")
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
	"flow_bound_receiver__go": flow_bound_receiver__go,
	"flow_bound_receiver__chan": flow_bound_receiver__chan,
	"flow_bound_receiver__wg": flow_bound_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
