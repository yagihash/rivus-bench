package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("fixture.go:15:6 flowApply")
	return f(a)
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:19:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:23:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxRes <- r
}

func flow_generic_call__go() {rt.P("fixture.go:30:6 flow_generic_call__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:38:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:42:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxCh <- r
}

func flow_generic_call__chan() {rt.P("fixture.go:49:6 flow_generic_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:57:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:61:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_generic_call__wg() {rt.P("fixture.go:69:6 flow_generic_call__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:80:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:84:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:91:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:99:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:103:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:110:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:118:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:122:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:130:6 ctrl_1__wg")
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
	"flow_generic_call__go": flow_generic_call__go,
	"flow_generic_call__chan": flow_generic_call__chan,
	"flow_generic_call__wg": flow_generic_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
