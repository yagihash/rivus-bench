package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_method_deref__go struct{ base int }

func (a flowAcc_flow_method_deref__go) add(n int) int {rt.P("fixture.go:17:40 flowAcc_flow_method_deref__go.add")
	return a.base + n
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:21:6 ctxGoE")
	acc := flowAcc_flow_method_deref__go{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	ctxRes <- r
}

func flow_method_deref__go() {rt.P("fixture.go:31:6 flow_method_deref__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowAcc_flow_method_deref__chan struct{ base int }

func (a flowAcc_flow_method_deref__chan) add(n int) int {rt.P("fixture.go:41:42 flowAcc_flow_method_deref__chan.add")
	return a.base + n
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:45:6 ctxChanE")
	acc := flowAcc_flow_method_deref__chan{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	ctxCh <- r
}

func flow_method_deref__chan() {rt.P("fixture.go:55:6 flow_method_deref__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowAcc_flow_method_deref__wg struct{ base int }

func (a flowAcc_flow_method_deref__wg) add(n int) int {rt.P("fixture.go:65:40 flowAcc_flow_method_deref__wg.add")
	return a.base + n
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:69:6 ctxWgE")
	acc := flowAcc_flow_method_deref__wg{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_method_deref__wg() {rt.P("fixture.go:80:6 flow_method_deref__wg")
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

func (a flowAcc_ctrl_1__go) add(n int) int {rt.P("fixture.go:93:29 flowAcc_ctrl_1__go.add")
	return a.base + n
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:97:6 ctxGoC")
	acc := flowAcc_ctrl_1__go{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:107:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowAcc_ctrl_1__chan struct{ base int }

func (a flowAcc_ctrl_1__chan) add(n int) int {rt.P("fixture.go:117:31 flowAcc_ctrl_1__chan.add")
	return a.base + n
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:121:6 ctxChanC")
	acc := flowAcc_ctrl_1__chan{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:131:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowAcc_ctrl_1__wg struct{ base int }

func (a flowAcc_ctrl_1__wg) add(n int) int {rt.P("fixture.go:141:29 flowAcc_ctrl_1__wg.add")
	return a.base + n
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:145:6 ctxWgC")
	acc := flowAcc_ctrl_1__wg{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:156:6 ctrl_1__wg")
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
	"flow_method_deref__go": flow_method_deref__go,
	"flow_method_deref__chan": flow_method_deref__chan,
	"flow_method_deref__wg": flow_method_deref__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
