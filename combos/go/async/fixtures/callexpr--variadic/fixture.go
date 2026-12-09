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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:22:6 ctxGoE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__go(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__go(s...)
	}
	sink(r)
	close(ctxDone)
}

func flow_variadic_first__go() {rt.P("fixture.go:36:6 flow_variadic_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowSumflow_variadic_first__chan(xs ...int) int {rt.P("fixture.go:43:6 flowSumflow_variadic_first__chan")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:50:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__chan(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__chan(s...)
	}
	sink(r)
	close(ctxDone)
}

func flow_variadic_first__chan() {rt.P("fixture.go:65:6 flow_variadic_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSumflow_variadic_first__wg(xs ...int) int {rt.P("fixture.go:74:6 flowSumflow_variadic_first__wg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:81:6 ctxWgE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__wg(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__wg(s...)
	}
	sink(r)
	ctxGroup.Done()
}

func flow_variadic_first__wg() {rt.P("fixture.go:95:6 flow_variadic_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSumctrl_1__go(xs ...int) int {rt.P("fixture.go:103:6 flowSumctrl_1__go")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:110:6 ctxGoC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__go(x, y)
	if rt.D() {
		r = flowSumctrl_1__go(s...)
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:124:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowSumctrl_1__chan(xs ...int) int {rt.P("fixture.go:131:6 flowSumctrl_1__chan")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:138:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__chan(x, y)
	if rt.D() {
		r = flowSumctrl_1__chan(s...)
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:153:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSumctrl_1__wg(xs ...int) int {rt.P("fixture.go:162:6 flowSumctrl_1__wg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:169:6 ctxWgC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__wg(x, y)
	if rt.D() {
		r = flowSumctrl_1__wg(s...)
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:183:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSumflow_variadic_first_string__go(xs ...string) string {rt.P("fixture.go:191:6 flowSumflow_variadic_first_string__go")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:198:6 ctxGoSE")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__go(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__go(s...)
	}
	sinkString(r)
	close(ctxDone)
}

func flow_variadic_first_string__go() {rt.P("fixture.go:212:6 flow_variadic_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowSumflow_variadic_first_string__chan(xs ...string) string {rt.P("fixture.go:219:6 flowSumflow_variadic_first_string__chan")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:226:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__chan(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__chan(s...)
	}
	sinkString(r)
	close(ctxDone)
}

func flow_variadic_first_string__chan() {rt.P("fixture.go:241:6 flow_variadic_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSumflow_variadic_first_string__wg(xs ...string) string {rt.P("fixture.go:250:6 flowSumflow_variadic_first_string__wg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:257:6 ctxWgSE")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__wg(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__wg(s...)
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_variadic_first_string__wg() {rt.P("fixture.go:271:6 flow_variadic_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSumctrl_2__go(xs ...string) string {rt.P("fixture.go:279:6 flowSumctrl_2__go")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:286:6 ctxGoSC")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__go(x, y)
	if rt.D() {
		r = flowSumctrl_2__go(s...)
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:300:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowSumctrl_2__chan(xs ...string) string {rt.P("fixture.go:307:6 flowSumctrl_2__chan")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:314:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__chan(x, y)
	if rt.D() {
		r = flowSumctrl_2__chan(s...)
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:329:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSumctrl_2__wg(xs ...string) string {rt.P("fixture.go:338:6 flowSumctrl_2__wg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:345:6 ctxWgSC")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__wg(x, y)
	if rt.D() {
		r = flowSumctrl_2__wg(s...)
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:359:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_variadic_first__go": flow_variadic_first__go,
	"flow_variadic_first__chan": flow_variadic_first__chan,
	"flow_variadic_first__wg": flow_variadic_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_variadic_first_string__go": flow_variadic_first_string__go,
	"flow_variadic_first_string__chan": flow_variadic_first_string__chan,
	"flow_variadic_first_string__wg": flow_variadic_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
