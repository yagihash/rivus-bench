package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSeqflow_iterator_yield__go(n int) func(func(int) bool) {rt.P("fixture.go:15:6 flowSeqflow_iterator_yield__go")
	return func(yield func(int) bool) {rt.P("fixture.go:16:9 func-lit")
		yield(n)
	}
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:21:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__go(x) {rt.PB("fixture.go:26:2 range-body")
		r = v
	}
	ctxRes <- r
}

func flow_iterator_yield__go() {rt.P("fixture.go:32:6 flow_iterator_yield__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSeqflow_iterator_yield__chan(n int) func(func(int) bool) {rt.P("fixture.go:40:6 flowSeqflow_iterator_yield__chan")
	return func(yield func(int) bool) {rt.P("fixture.go:41:9 func-lit")
		yield(n)
	}
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:46:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__chan(x) {rt.PB("fixture.go:51:2 range-body")
		r = v
	}
	ctxCh <- r
}

func flow_iterator_yield__chan() {rt.P("fixture.go:57:6 flow_iterator_yield__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSeqflow_iterator_yield__wg(n int) func(func(int) bool) {rt.P("fixture.go:65:6 flowSeqflow_iterator_yield__wg")
	return func(yield func(int) bool) {rt.P("fixture.go:66:9 func-lit")
		yield(n)
	}
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:71:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__wg(x) {rt.PB("fixture.go:76:2 range-body")
		r = v
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_iterator_yield__wg() {rt.P("fixture.go:83:6 flow_iterator_yield__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowSeqctrl_1__go(n int) func(func(int) bool) {rt.P("fixture.go:94:6 flowSeqctrl_1__go")
	return func(yield func(int) bool) {rt.P("fixture.go:95:9 func-lit")
		yield(n)
	}
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:100:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__go(x) {rt.PB("fixture.go:105:2 range-body")
		r = v
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:111:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSeqctrl_1__chan(n int) func(func(int) bool) {rt.P("fixture.go:119:6 flowSeqctrl_1__chan")
	return func(yield func(int) bool) {rt.P("fixture.go:120:9 func-lit")
		yield(n)
	}
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:125:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__chan(x) {rt.PB("fixture.go:130:2 range-body")
		r = v
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:136:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSeqctrl_1__wg(n int) func(func(int) bool) {rt.P("fixture.go:144:6 flowSeqctrl_1__wg")
	return func(yield func(int) bool) {rt.P("fixture.go:145:9 func-lit")
		yield(n)
	}
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:150:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__wg(x) {rt.PB("fixture.go:155:2 range-body")
		r = v
	}
	*ctxOut = r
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
	"flow_iterator_yield__go": flow_iterator_yield__go,
	"flow_iterator_yield__chan": flow_iterator_yield__chan,
	"flow_iterator_yield__wg": flow_iterator_yield__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
