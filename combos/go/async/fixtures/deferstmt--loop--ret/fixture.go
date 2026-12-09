package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_lifo__go_store(p *int, v int) {rt.P("fixture.go:15:6 flow_defer_lifo__go_store")
	*p = v
}

func flow_defer_lifo__go_loop(p *int, xs [2]int) {rt.P("fixture.go:19:6 flow_defer_lifo__go_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__go_store(p, xs[i])
	}
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:25:6 ctxGoE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__go_loop(&x, [2]int{a, b})
	ctxRes <- x
}

func flow_defer_lifo__go() {rt.P("fixture.go:33:6 flow_defer_lifo__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_defer_lifo__chan_store(p *int, v int) {rt.P("fixture.go:41:6 flow_defer_lifo__chan_store")
	*p = v
}

func flow_defer_lifo__chan_loop(p *int, xs [2]int) {rt.P("fixture.go:45:6 flow_defer_lifo__chan_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__chan_store(p, xs[i])
	}
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:51:6 ctxChanE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__chan_loop(&x, [2]int{a, b})
	ctxCh <- x
}

func flow_defer_lifo__chan() {rt.P("fixture.go:59:6 flow_defer_lifo__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_defer_lifo__wg_store(p *int, v int) {rt.P("fixture.go:67:6 flow_defer_lifo__wg_store")
	*p = v
}

func flow_defer_lifo__wg_loop(p *int, xs [2]int) {rt.P("fixture.go:71:6 flow_defer_lifo__wg_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__wg_store(p, xs[i])
	}
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:77:6 ctxWgE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__wg_loop(&x, [2]int{a, b})
	*ctxOut = x
	ctxGroup.Done()
}

func flow_defer_lifo__wg() {rt.P("fixture.go:86:6 flow_defer_lifo__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_store(p *int, v int) {rt.P("fixture.go:97:6 ctrl_1__go_store")
	*p = v
}

func ctrl_1__go_loop(p *int, xs [2]int) {rt.P("fixture.go:101:6 ctrl_1__go_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__go_store(p, xs[i])
	}
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:107:6 ctxGoC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__go_loop(&x, [2]int{a, b})
	ctxRes <- x
}

func ctrl_1__go() {rt.P("fixture.go:115:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_store(p *int, v int) {rt.P("fixture.go:123:6 ctrl_1__chan_store")
	*p = v
}

func ctrl_1__chan_loop(p *int, xs [2]int) {rt.P("fixture.go:127:6 ctrl_1__chan_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__chan_store(p, xs[i])
	}
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:133:6 ctxChanC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__chan_loop(&x, [2]int{a, b})
	ctxCh <- x
}

func ctrl_1__chan() {rt.P("fixture.go:141:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_store(p *int, v int) {rt.P("fixture.go:149:6 ctrl_1__wg_store")
	*p = v
}

func ctrl_1__wg_loop(p *int, xs [2]int) {rt.P("fixture.go:153:6 ctrl_1__wg_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__wg_store(p, xs[i])
	}
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:159:6 ctxWgC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__wg_loop(&x, [2]int{a, b})
	*ctxOut = x
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:168:6 ctrl_1__wg")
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
	"flow_defer_lifo__go": flow_defer_lifo__go,
	"flow_defer_lifo__chan": flow_defer_lifo__chan,
	"flow_defer_lifo__wg": flow_defer_lifo__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
