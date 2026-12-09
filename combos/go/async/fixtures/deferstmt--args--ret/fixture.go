package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_args_at_statement__go_store(p *int, v int) {rt.P("fixture.go:15:6 flow_defer_args_at_statement__go_store")
	*p = v
}

func flow_defer_args_at_statement__go_args(p *int, x, y int) {rt.P("fixture.go:19:6 flow_defer_args_at_statement__go_args")
	defer flow_defer_args_at_statement__go_store(p, x)
	x = y
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:24:6 ctxGoE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__go_args(&x, a, b)
	ctxRes <- x
}

func flow_defer_args_at_statement__go() {rt.P("fixture.go:32:6 flow_defer_args_at_statement__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_defer_args_at_statement__chan_store(p *int, v int) {rt.P("fixture.go:40:6 flow_defer_args_at_statement__chan_store")
	*p = v
}

func flow_defer_args_at_statement__chan_args(p *int, x, y int) {rt.P("fixture.go:44:6 flow_defer_args_at_statement__chan_args")
	defer flow_defer_args_at_statement__chan_store(p, x)
	x = y
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:49:6 ctxChanE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__chan_args(&x, a, b)
	ctxCh <- x
}

func flow_defer_args_at_statement__chan() {rt.P("fixture.go:57:6 flow_defer_args_at_statement__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_defer_args_at_statement__wg_store(p *int, v int) {rt.P("fixture.go:65:6 flow_defer_args_at_statement__wg_store")
	*p = v
}

func flow_defer_args_at_statement__wg_args(p *int, x, y int) {rt.P("fixture.go:69:6 flow_defer_args_at_statement__wg_args")
	defer flow_defer_args_at_statement__wg_store(p, x)
	x = y
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:74:6 ctxWgE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__wg_args(&x, a, b)
	*ctxOut = x
	ctxGroup.Done()
}

func flow_defer_args_at_statement__wg() {rt.P("fixture.go:83:6 flow_defer_args_at_statement__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_store(p *int, v int) {rt.P("fixture.go:94:6 ctrl_1__go_store")
	*p = v
}

func ctrl_1__go_args(p *int, x, y int) {rt.P("fixture.go:98:6 ctrl_1__go_args")
	defer ctrl_1__go_store(p, x)
	x = y
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:103:6 ctxGoC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__go_args(&x, a, b)
	ctxRes <- x
}

func ctrl_1__go() {rt.P("fixture.go:111:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_store(p *int, v int) {rt.P("fixture.go:119:6 ctrl_1__chan_store")
	*p = v
}

func ctrl_1__chan_args(p *int, x, y int) {rt.P("fixture.go:123:6 ctrl_1__chan_args")
	defer ctrl_1__chan_store(p, x)
	x = y
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:128:6 ctxChanC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__chan_args(&x, a, b)
	ctxCh <- x
}

func ctrl_1__chan() {rt.P("fixture.go:136:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_store(p *int, v int) {rt.P("fixture.go:144:6 ctrl_1__wg_store")
	*p = v
}

func ctrl_1__wg_args(p *int, x, y int) {rt.P("fixture.go:148:6 ctrl_1__wg_args")
	defer ctrl_1__wg_store(p, x)
	x = y
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:153:6 ctxWgC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__wg_args(&x, a, b)
	*ctxOut = x
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:162:6 ctrl_1__wg")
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
	"flow_defer_args_at_statement__go": flow_defer_args_at_statement__go,
	"flow_defer_args_at_statement__chan": flow_defer_args_at_statement__chan,
	"flow_defer_args_at_statement__wg": flow_defer_args_at_statement__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
