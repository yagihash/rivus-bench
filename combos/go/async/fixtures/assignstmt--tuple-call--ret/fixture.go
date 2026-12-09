package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tuple_second__go_pair(p, q int) (int, int) {rt.P("fixture.go:15:6 flow_tuple_second__go_pair")
	return q, p
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:19:6 ctxGoE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__go_pair(p, q)
	_ = b
	ctxRes <- a
}

func flow_tuple_second__go() {rt.P("fixture.go:29:6 flow_tuple_second__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_tuple_second__chan_pair(p, q int) (int, int) {rt.P("fixture.go:37:6 flow_tuple_second__chan_pair")
	return q, p
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:41:6 ctxChanE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__chan_pair(p, q)
	_ = b
	ctxCh <- a
}

func flow_tuple_second__chan() {rt.P("fixture.go:51:6 flow_tuple_second__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_tuple_second__wg_pair(p, q int) (int, int) {rt.P("fixture.go:59:6 flow_tuple_second__wg_pair")
	return q, p
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:63:6 ctxWgE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__wg_pair(p, q)
	_ = b
	*ctxOut = a
	ctxGroup.Done()
}

func flow_tuple_second__wg() {rt.P("fixture.go:74:6 flow_tuple_second__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_pair(p, q int) (int, int) {rt.P("fixture.go:85:6 ctrl_1__go_pair")
	return q, p
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:89:6 ctxGoC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__go_pair(p, q)
	_ = b
	ctxRes <- a
}

func ctrl_1__go() {rt.P("fixture.go:99:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_pair(p, q int) (int, int) {rt.P("fixture.go:107:6 ctrl_1__chan_pair")
	return q, p
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:111:6 ctxChanC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__chan_pair(p, q)
	_ = b
	ctxCh <- a
}

func ctrl_1__chan() {rt.P("fixture.go:121:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_pair(p, q int) (int, int) {rt.P("fixture.go:129:6 ctrl_1__wg_pair")
	return q, p
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:133:6 ctxWgC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__wg_pair(p, q)
	_ = b
	*ctxOut = a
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
	"flow_tuple_second__go": flow_tuple_second__go,
	"flow_tuple_second__chan": flow_tuple_second__chan,
	"flow_tuple_second__wg": flow_tuple_second__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
