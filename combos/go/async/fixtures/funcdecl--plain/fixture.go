package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick_flow_param_result__go(a, b int, rest ...int) (r int) {rt.P("fixture.go:15:6 flowPick_flow_param_result__go")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:24:6 ctxGoE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__go(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__go(x, y, z)
	}
	sink(r)
	close(ctxDone)
}

func flow_param_result__go() {rt.P("fixture.go:36:6 flow_param_result__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowPick_flow_param_result__chan(a, b int, rest ...int) (r int) {rt.P("fixture.go:43:6 flowPick_flow_param_result__chan")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:52:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__chan(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__chan(x, y, z)
	}
	sink(r)
	close(ctxDone)
}

func flow_param_result__chan() {rt.P("fixture.go:65:6 flow_param_result__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPick_flow_param_result__wg(a, b int, rest ...int) (r int) {rt.P("fixture.go:74:6 flowPick_flow_param_result__wg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:83:6 ctxWgE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__wg(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__wg(x, y, z)
	}
	sink(r)
	ctxGroup.Done()
}

func flow_param_result__wg() {rt.P("fixture.go:95:6 flow_param_result__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPick_ctrl_1__go(a, b int, rest ...int) (r int) {rt.P("fixture.go:103:6 flowPick_ctrl_1__go")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:112:6 ctxGoC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__go(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__go(x, y, z)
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

func flowPick_ctrl_1__chan(a, b int, rest ...int) (r int) {rt.P("fixture.go:131:6 flowPick_ctrl_1__chan")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:140:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__chan(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__chan(x, y, z)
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

func flowPick_ctrl_1__wg(a, b int, rest ...int) (r int) {rt.P("fixture.go:162:6 flowPick_ctrl_1__wg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:171:6 ctxWgC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__wg(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__wg(x, y, z)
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

func flowPick_flow_param_result_string__go(a, b string, rest ...string) (r string) {rt.P("fixture.go:191:6 flowPick_flow_param_result_string__go")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:200:6 ctxGoSE")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__go(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__go(x, y, z)
	}
	sinkString(r)
	close(ctxDone)
}

func flow_param_result_string__go() {rt.P("fixture.go:212:6 flow_param_result_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowPick_flow_param_result_string__chan(a, b string, rest ...string) (r string) {rt.P("fixture.go:219:6 flowPick_flow_param_result_string__chan")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:228:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__chan(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__chan(x, y, z)
	}
	sinkString(r)
	close(ctxDone)
}

func flow_param_result_string__chan() {rt.P("fixture.go:241:6 flow_param_result_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPick_flow_param_result_string__wg(a, b string, rest ...string) (r string) {rt.P("fixture.go:250:6 flowPick_flow_param_result_string__wg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:259:6 ctxWgSE")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__wg(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__wg(x, y, z)
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_param_result_string__wg() {rt.P("fixture.go:271:6 flow_param_result_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPick_ctrl_2__go(a, b string, rest ...string) (r string) {rt.P("fixture.go:279:6 flowPick_ctrl_2__go")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:288:6 ctxGoSC")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__go(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__go(x, y, z)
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

func flowPick_ctrl_2__chan(a, b string, rest ...string) (r string) {rt.P("fixture.go:307:6 flowPick_ctrl_2__chan")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:316:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__chan(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__chan(x, y, z)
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

func flowPick_ctrl_2__wg(a, b string, rest ...string) (r string) {rt.P("fixture.go:338:6 flowPick_ctrl_2__wg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:347:6 ctxWgSC")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__wg(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__wg(x, y, z)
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
	"flow_param_result__go": flow_param_result__go,
	"flow_param_result__chan": flow_param_result__chan,
	"flow_param_result__wg": flow_param_result__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_param_result_string__go": flow_param_result_string__go,
	"flow_param_result_string__chan": flow_param_result_string__chan,
	"flow_param_result_string__wg": flow_param_result_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
