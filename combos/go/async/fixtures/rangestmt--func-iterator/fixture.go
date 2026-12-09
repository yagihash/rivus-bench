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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:21:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__go(x) {rt.PB("fixture.go:26:2 range-body")
		r = v
	}
	sink(r)
	close(ctxDone)
}

func flow_iterator_yield__go() {rt.P("fixture.go:33:6 flow_iterator_yield__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowSeqflow_iterator_yield__chan(n int) func(func(int) bool) {rt.P("fixture.go:40:6 flowSeqflow_iterator_yield__chan")
	return func(yield func(int) bool) {rt.P("fixture.go:41:9 func-lit")
		yield(n)
	}
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:46:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__chan(x) {rt.PB("fixture.go:52:2 range-body")
		r = v
	}
	sink(r)
	close(ctxDone)
}

func flow_iterator_yield__chan() {rt.P("fixture.go:59:6 flow_iterator_yield__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSeqflow_iterator_yield__wg(n int) func(func(int) bool) {rt.P("fixture.go:68:6 flowSeqflow_iterator_yield__wg")
	return func(yield func(int) bool) {rt.P("fixture.go:69:9 func-lit")
		yield(n)
	}
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:74:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__wg(x) {rt.PB("fixture.go:79:2 range-body")
		r = v
	}
	sink(r)
	ctxGroup.Done()
}

func flow_iterator_yield__wg() {rt.P("fixture.go:86:6 flow_iterator_yield__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSeqctrl_1__go(n int) func(func(int) bool) {rt.P("fixture.go:94:6 flowSeqctrl_1__go")
	return func(yield func(int) bool) {rt.P("fixture.go:95:9 func-lit")
		yield(n)
	}
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:100:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__go(x) {rt.PB("fixture.go:105:2 range-body")
		r = v
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:112:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowSeqctrl_1__chan(n int) func(func(int) bool) {rt.P("fixture.go:119:6 flowSeqctrl_1__chan")
	return func(yield func(int) bool) {rt.P("fixture.go:120:9 func-lit")
		yield(n)
	}
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:125:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__chan(x) {rt.PB("fixture.go:131:2 range-body")
		r = v
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:138:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSeqctrl_1__wg(n int) func(func(int) bool) {rt.P("fixture.go:147:6 flowSeqctrl_1__wg")
	return func(yield func(int) bool) {rt.P("fixture.go:148:9 func-lit")
		yield(n)
	}
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:153:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__wg(x) {rt.PB("fixture.go:158:2 range-body")
		r = v
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:165:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSeqflow_iterator_yield_string__go(n string) func(func(string) bool) {rt.P("fixture.go:173:6 flowSeqflow_iterator_yield_string__go")
	return func(yield func(string) bool) {rt.P("fixture.go:174:9 func-lit")
		yield(n)
	}
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:179:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__go(x) {rt.PB("fixture.go:184:2 range-body")
		r = v
	}
	sinkString(r)
	close(ctxDone)
}

func flow_iterator_yield_string__go() {rt.P("fixture.go:191:6 flow_iterator_yield_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowSeqflow_iterator_yield_string__chan(n string) func(func(string) bool) {rt.P("fixture.go:198:6 flowSeqflow_iterator_yield_string__chan")
	return func(yield func(string) bool) {rt.P("fixture.go:199:9 func-lit")
		yield(n)
	}
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:204:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__chan(x) {rt.PB("fixture.go:210:2 range-body")
		r = v
	}
	sinkString(r)
	close(ctxDone)
}

func flow_iterator_yield_string__chan() {rt.P("fixture.go:217:6 flow_iterator_yield_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSeqflow_iterator_yield_string__wg(n string) func(func(string) bool) {rt.P("fixture.go:226:6 flowSeqflow_iterator_yield_string__wg")
	return func(yield func(string) bool) {rt.P("fixture.go:227:9 func-lit")
		yield(n)
	}
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:232:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__wg(x) {rt.PB("fixture.go:237:2 range-body")
		r = v
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_iterator_yield_string__wg() {rt.P("fixture.go:244:6 flow_iterator_yield_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSeqctrl_2__go(n string) func(func(string) bool) {rt.P("fixture.go:252:6 flowSeqctrl_2__go")
	return func(yield func(string) bool) {rt.P("fixture.go:253:9 func-lit")
		yield(n)
	}
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:258:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__go(x) {rt.PB("fixture.go:263:2 range-body")
		r = v
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:270:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowSeqctrl_2__chan(n string) func(func(string) bool) {rt.P("fixture.go:277:6 flowSeqctrl_2__chan")
	return func(yield func(string) bool) {rt.P("fixture.go:278:9 func-lit")
		yield(n)
	}
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:283:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__chan(x) {rt.PB("fixture.go:289:2 range-body")
		r = v
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:296:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSeqctrl_2__wg(n string) func(func(string) bool) {rt.P("fixture.go:305:6 flowSeqctrl_2__wg")
	return func(yield func(string) bool) {rt.P("fixture.go:306:9 func-lit")
		yield(n)
	}
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:311:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__wg(x) {rt.PB("fixture.go:316:2 range-body")
		r = v
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:323:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_iterator_yield__go": flow_iterator_yield__go,
	"flow_iterator_yield__chan": flow_iterator_yield__chan,
	"flow_iterator_yield__wg": flow_iterator_yield__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_iterator_yield_string__go": flow_iterator_yield_string__go,
	"flow_iterator_yield_string__chan": flow_iterator_yield_string__chan,
	"flow_iterator_yield_string__wg": flow_iterator_yield_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
