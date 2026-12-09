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
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:17:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	ctxRes <- r
}

func flow_closure_capture__go() {rt.P("fixture.go:27:6 flow_closure_capture__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:35:6 ctxChanE")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:37:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	ctxCh <- r
}

func flow_closure_capture__chan() {rt.P("fixture.go:47:6 flow_closure_capture__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:55:6 ctxWgE")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:57:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_closure_capture__wg() {rt.P("fixture.go:68:6 flow_closure_capture__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:79:6 ctxGoC")
	k := 10
	f := func(n int) int {rt.P("fixture.go:81:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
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
	k := 10
	f := func(n int) int {rt.P("fixture.go:101:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:111:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:119:6 ctxWgC")
	k := 10
	f := func(n int) int {rt.P("fixture.go:121:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:132:6 ctrl_1__wg")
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
	"flow_closure_capture__go": flow_closure_capture__go,
	"flow_closure_capture__chan": flow_closure_capture__chan,
	"flow_closure_capture__wg": flow_closure_capture__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
