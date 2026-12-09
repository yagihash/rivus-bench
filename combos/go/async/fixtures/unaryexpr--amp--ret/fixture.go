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
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	ctxRes <- r
}

func flow_amp_alias__go() {rt.P("fixture.go:23:6 flow_amp_alias__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:31:6 ctxChanE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	ctxCh <- r
}

func flow_amp_alias__chan() {rt.P("fixture.go:39:6 flow_amp_alias__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:47:6 ctxWgE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	*ctxOut = r
	ctxGroup.Done()
}

func flow_amp_alias__wg() {rt.P("fixture.go:56:6 flow_amp_alias__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:67:6 ctxGoC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:75:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:83:6 ctxChanC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:91:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:99:6 ctxWgC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:108:6 ctrl_1__wg")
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
	"flow_amp_alias__go": flow_amp_alias__go,
	"flow_amp_alias__chan": flow_amp_alias__chan,
	"flow_amp_alias__wg": flow_amp_alias__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
