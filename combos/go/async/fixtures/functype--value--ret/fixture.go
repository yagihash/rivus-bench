package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call__go_keep(n int) int {rt.P("fixture.go:15:6 flow_value_call__go_keep")
	return n
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:19:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__go_keep
	r := f(x)
	ctxRes <- r
}

func flow_value_call__go() {rt.P("fixture.go:28:6 flow_value_call__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_value_call__chan_keep(n int) int {rt.P("fixture.go:36:6 flow_value_call__chan_keep")
	return n
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:40:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__chan_keep
	r := f(x)
	ctxCh <- r
}

func flow_value_call__chan() {rt.P("fixture.go:49:6 flow_value_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_value_call__wg_keep(n int) int {rt.P("fixture.go:57:6 flow_value_call__wg_keep")
	return n
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:61:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__wg_keep
	r := f(x)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_value_call__wg() {rt.P("fixture.go:71:6 flow_value_call__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_keep(n int) int {rt.P("fixture.go:82:6 ctrl_1__go_keep")
	return n
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:86:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__go_keep
	r := f(x)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:95:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_keep(n int) int {rt.P("fixture.go:103:6 ctrl_1__chan_keep")
	return n
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:107:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__chan_keep
	r := f(x)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:116:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_keep(n int) int {rt.P("fixture.go:124:6 ctrl_1__wg_keep")
	return n
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:128:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__wg_keep
	r := f(x)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:138:6 ctrl_1__wg")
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
	"flow_value_call__go": flow_value_call__go,
	"flow_value_call__chan": flow_value_call__chan,
	"flow_value_call__wg": flow_value_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
