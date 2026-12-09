package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect__go_work(p *int, v int) int {rt.P("fixture.go:15:6 flow_call_effect__go_work")
	*p = v
	return v
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:20:6 ctxGoE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__go_work(&x, a)
	ctxRes <- x
}

func flow_call_effect__go() {rt.P("fixture.go:29:6 flow_call_effect__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_call_effect__chan_work(p *int, v int) int {rt.P("fixture.go:37:6 flow_call_effect__chan_work")
	*p = v
	return v
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:42:6 ctxChanE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__chan_work(&x, a)
	ctxCh <- x
}

func flow_call_effect__chan() {rt.P("fixture.go:51:6 flow_call_effect__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_call_effect__wg_work(p *int, v int) int {rt.P("fixture.go:59:6 flow_call_effect__wg_work")
	*p = v
	return v
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:64:6 ctxWgE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__wg_work(&x, a)
	*ctxOut = x
	ctxGroup.Done()
}

func flow_call_effect__wg() {rt.P("fixture.go:74:6 flow_call_effect__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_work(p *int, v int) int {rt.P("fixture.go:85:6 ctrl_1__go_work")
	*p = v
	return v
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:90:6 ctxGoC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__go_work(&x, a)
	ctxRes <- x
}

func ctrl_1__go() {rt.P("fixture.go:99:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_work(p *int, v int) int {rt.P("fixture.go:107:6 ctrl_1__chan_work")
	*p = v
	return v
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:112:6 ctxChanC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__chan_work(&x, a)
	ctxCh <- x
}

func ctrl_1__chan() {rt.P("fixture.go:121:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_work(p *int, v int) int {rt.P("fixture.go:129:6 ctrl_1__wg_work")
	*p = v
	return v
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:134:6 ctxWgC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__wg_work(&x, a)
	*ctxOut = x
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:144:6 ctrl_1__wg")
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
	"flow_call_effect__go": flow_call_effect__go,
	"flow_call_effect__chan": flow_call_effect__chan,
	"flow_call_effect__wg": flow_call_effect__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
