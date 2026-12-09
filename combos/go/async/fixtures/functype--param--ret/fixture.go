package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_param_call__go_apply(f func(int) int, n int) int {rt.P("fixture.go:15:6 flow_param_call__go_apply")
	return f(n)
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:19:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:23:7 func-lit")
		return n
	}
	r := flow_param_call__go_apply(f, x)
	ctxRes <- r
}

func flow_param_call__go() {rt.P("fixture.go:30:6 flow_param_call__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_param_call__chan_apply(f func(int) int, n int) int {rt.P("fixture.go:38:6 flow_param_call__chan_apply")
	return f(n)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:42:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:46:7 func-lit")
		return n
	}
	r := flow_param_call__chan_apply(f, x)
	ctxCh <- r
}

func flow_param_call__chan() {rt.P("fixture.go:53:6 flow_param_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_param_call__wg_apply(f func(int) int, n int) int {rt.P("fixture.go:61:6 flow_param_call__wg_apply")
	return f(n)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:65:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:69:7 func-lit")
		return n
	}
	r := flow_param_call__wg_apply(f, x)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_param_call__wg() {rt.P("fixture.go:77:6 flow_param_call__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_apply(f func(int) int, n int) int {rt.P("fixture.go:88:6 ctrl_1__go_apply")
	return f(n)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:92:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:96:7 func-lit")
		return n
	}
	r := ctrl_1__go_apply(f, x)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:103:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_apply(f func(int) int, n int) int {rt.P("fixture.go:111:6 ctrl_1__chan_apply")
	return f(n)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:115:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:119:7 func-lit")
		return n
	}
	r := ctrl_1__chan_apply(f, x)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:126:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_apply(f func(int) int, n int) int {rt.P("fixture.go:134:6 ctrl_1__wg_apply")
	return f(n)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:138:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:142:7 func-lit")
		return n
	}
	r := ctrl_1__wg_apply(f, x)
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
	"flow_param_call__go": flow_param_call__go,
	"flow_param_call__chan": flow_param_call__chan,
	"flow_param_call__wg": flow_param_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
