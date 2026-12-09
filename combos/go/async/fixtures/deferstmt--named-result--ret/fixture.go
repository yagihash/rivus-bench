package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_result__go_named(a int) (r int) {rt.P("fixture.go:15:6 flow_defer_result__go_named")
	defer func() {rt.P("fixture.go:16:8 func-lit")
		r += a
	}()
	return 0
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:22:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__go_named(a)
	ctxRes <- r
}

func flow_defer_result__go() {rt.P("fixture.go:30:6 flow_defer_result__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_defer_result__chan_named(a int) (r int) {rt.P("fixture.go:38:6 flow_defer_result__chan_named")
	defer func() {rt.P("fixture.go:39:8 func-lit")
		r += a
	}()
	return 0
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:45:6 ctxChanE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__chan_named(a)
	ctxCh <- r
}

func flow_defer_result__chan() {rt.P("fixture.go:53:6 flow_defer_result__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_defer_result__wg_named(a int) (r int) {rt.P("fixture.go:61:6 flow_defer_result__wg_named")
	defer func() {rt.P("fixture.go:62:8 func-lit")
		r += a
	}()
	return 0
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:68:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__wg_named(a)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_defer_result__wg() {rt.P("fixture.go:77:6 flow_defer_result__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_named(a int) (r int) {rt.P("fixture.go:88:6 ctrl_1__go_named")
	defer func() {rt.P("fixture.go:89:8 func-lit")
		r += a
	}()
	return 0
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:95:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__go_named(a)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:103:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_named(a int) (r int) {rt.P("fixture.go:111:6 ctrl_1__chan_named")
	defer func() {rt.P("fixture.go:112:8 func-lit")
		r += a
	}()
	return 0
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:118:6 ctxChanC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__chan_named(a)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:126:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_named(a int) (r int) {rt.P("fixture.go:134:6 ctrl_1__wg_named")
	defer func() {rt.P("fixture.go:135:8 func-lit")
		r += a
	}()
	return 0
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:141:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__wg_named(a)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:150:6 ctrl_1__wg")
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
	"flow_defer_result__go": flow_defer_result__go,
	"flow_defer_result__chan": flow_defer_result__chan,
	"flow_defer_result__wg": flow_defer_result__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
