package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:15:6 ctxGoE")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	ctxRes <- x
}

func flow_step_deref__go() {rt.P("fixture.go:24:6 flow_step_deref__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:32:6 ctxChanE")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	ctxCh <- x
}

func flow_step_deref__chan() {rt.P("fixture.go:41:6 flow_step_deref__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:49:6 ctxWgE")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	*ctxOut = x
	ctxGroup.Done()
}

func flow_step_deref__wg() {rt.P("fixture.go:59:6 flow_step_deref__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:70:6 ctxGoC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	ctxRes <- x
}

func ctrl_1__go() {rt.P("fixture.go:79:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:87:6 ctxChanC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	ctxCh <- x
}

func ctrl_1__chan() {rt.P("fixture.go:96:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:104:6 ctxWgC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	*ctxOut = x
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:114:6 ctrl_1__wg")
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
	"flow_step_deref__go": flow_step_deref__go,
	"flow_step_deref__chan": flow_step_deref__chan,
	"flow_step_deref__wg": flow_step_deref__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
