package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowTflow_convert__go int

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:17:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__go(x)
	y := int(r)
	ctxRes <- y
}

func flow_convert__go() {rt.P("fixture.go:26:6 flow_convert__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowTflow_convert__chan int

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:36:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__chan(x)
	y := int(r)
	ctxCh <- y
}

func flow_convert__chan() {rt.P("fixture.go:45:6 flow_convert__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowTflow_convert__wg int

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:55:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__wg(x)
	y := int(r)
	*ctxOut = y
	ctxGroup.Done()
}

func flow_convert__wg() {rt.P("fixture.go:65:6 flow_convert__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowTctrl_1__go int

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:78:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__go(x)
	y := int(r)
	ctxRes <- y
}

func ctrl_1__go() {rt.P("fixture.go:87:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowTctrl_1__chan int

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:97:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__chan(x)
	y := int(r)
	ctxCh <- y
}

func ctrl_1__chan() {rt.P("fixture.go:106:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowTctrl_1__wg int

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:116:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__wg(x)
	y := int(r)
	*ctxOut = y
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:126:6 ctrl_1__wg")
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
	"flow_convert__go": flow_convert__go,
	"flow_convert__chan": flow_convert__chan,
	"flow_convert__wg": flow_convert__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
