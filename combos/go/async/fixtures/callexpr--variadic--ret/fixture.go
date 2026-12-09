package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSumflow_variadic_first__go(xs ...int) int {rt.P("fixture.go:15:6 flowSumflow_variadic_first__go")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:22:6 ctxGoE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__go(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__go(s...)
	}
	ctxRes <- r
}

func flow_variadic_first__go() {rt.P("fixture.go:35:6 flow_variadic_first__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSumflow_variadic_first__chan(xs ...int) int {rt.P("fixture.go:43:6 flowSumflow_variadic_first__chan")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:50:6 ctxChanE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__chan(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__chan(s...)
	}
	ctxCh <- r
}

func flow_variadic_first__chan() {rt.P("fixture.go:63:6 flow_variadic_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSumflow_variadic_first__wg(xs ...int) int {rt.P("fixture.go:71:6 flowSumflow_variadic_first__wg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:78:6 ctxWgE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__wg(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__wg(s...)
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_variadic_first__wg() {rt.P("fixture.go:92:6 flow_variadic_first__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowSumctrl_1__go(xs ...int) int {rt.P("fixture.go:103:6 flowSumctrl_1__go")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:110:6 ctxGoC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__go(x, y)
	if rt.D() {
		r = flowSumctrl_1__go(s...)
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:123:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSumctrl_1__chan(xs ...int) int {rt.P("fixture.go:131:6 flowSumctrl_1__chan")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:138:6 ctxChanC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__chan(x, y)
	if rt.D() {
		r = flowSumctrl_1__chan(s...)
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:151:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSumctrl_1__wg(xs ...int) int {rt.P("fixture.go:159:6 flowSumctrl_1__wg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:166:6 ctxWgC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__wg(x, y)
	if rt.D() {
		r = flowSumctrl_1__wg(s...)
	}
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:180:6 ctrl_1__wg")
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
	"flow_variadic_first__go": flow_variadic_first__go,
	"flow_variadic_first__chan": flow_variadic_first__chan,
	"flow_variadic_first__wg": flow_variadic_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
