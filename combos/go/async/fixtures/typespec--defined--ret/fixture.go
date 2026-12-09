package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum_flow_defined_receiver__go int

func (n flowNum_flow_defined_receiver__go) val() int {rt.P("fixture.go:17:44 flowNum_flow_defined_receiver__go.val")
	return int(n)
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:21:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__go(x)
	r := n.val()
	ctxRes <- r
}

func flow_defined_receiver__go() {rt.P("fixture.go:30:6 flow_defined_receiver__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowNum_flow_defined_receiver__chan int

func (n flowNum_flow_defined_receiver__chan) val() int {rt.P("fixture.go:40:46 flowNum_flow_defined_receiver__chan.val")
	return int(n)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:44:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__chan(x)
	r := n.val()
	ctxCh <- r
}

func flow_defined_receiver__chan() {rt.P("fixture.go:53:6 flow_defined_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowNum_flow_defined_receiver__wg int

func (n flowNum_flow_defined_receiver__wg) val() int {rt.P("fixture.go:63:44 flowNum_flow_defined_receiver__wg.val")
	return int(n)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:67:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__wg(x)
	r := n.val()
	*ctxOut = r
	ctxGroup.Done()
}

func flow_defined_receiver__wg() {rt.P("fixture.go:77:6 flow_defined_receiver__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowNum_ctrl_1__go int

func (n flowNum_ctrl_1__go) val() int {rt.P("fixture.go:90:29 flowNum_ctrl_1__go.val")
	return int(n)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:94:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__go(x)
	r := n.val()
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:103:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowNum_ctrl_1__chan int

func (n flowNum_ctrl_1__chan) val() int {rt.P("fixture.go:113:31 flowNum_ctrl_1__chan.val")
	return int(n)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:117:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__chan(x)
	r := n.val()
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:126:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowNum_ctrl_1__wg int

func (n flowNum_ctrl_1__wg) val() int {rt.P("fixture.go:136:29 flowNum_ctrl_1__wg.val")
	return int(n)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:140:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__wg(x)
	r := n.val()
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
	"flow_defined_receiver__go": flow_defined_receiver__go,
	"flow_defined_receiver__chan": flow_defined_receiver__chan,
	"flow_defined_receiver__wg": flow_defined_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
