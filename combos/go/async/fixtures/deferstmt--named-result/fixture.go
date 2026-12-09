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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:22:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__go_named(a)
	sink(r)
	close(ctxDone)
}

func flow_defer_result__go() {rt.P("fixture.go:31:6 flow_defer_result__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_defer_result__chan_named(a int) (r int) {rt.P("fixture.go:38:6 flow_defer_result__chan_named")
	defer func() {rt.P("fixture.go:39:8 func-lit")
		r += a
	}()
	return 0
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:45:6 ctxChanE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__chan_named(a)
	sink(r)
	close(ctxDone)
}

func flow_defer_result__chan() {rt.P("fixture.go:55:6 flow_defer_result__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_defer_result__wg_named(a int) (r int) {rt.P("fixture.go:64:6 flow_defer_result__wg_named")
	defer func() {rt.P("fixture.go:65:8 func-lit")
		r += a
	}()
	return 0
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:71:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__wg_named(a)
	sink(r)
	ctxGroup.Done()
}

func flow_defer_result__wg() {rt.P("fixture.go:80:6 flow_defer_result__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_named(a int) (r int) {rt.P("fixture.go:88:6 ctrl_1__go_named")
	defer func() {rt.P("fixture.go:89:8 func-lit")
		r += a
	}()
	return 0
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:95:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__go_named(a)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:104:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_named(a int) (r int) {rt.P("fixture.go:111:6 ctrl_1__chan_named")
	defer func() {rt.P("fixture.go:112:8 func-lit")
		r += a
	}()
	return 0
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:118:6 ctxChanC")
	ctxSrc := <-ctxCh
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__chan_named(a)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:128:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_named(a int) (r int) {rt.P("fixture.go:137:6 ctrl_1__wg_named")
	defer func() {rt.P("fixture.go:138:8 func-lit")
		r += a
	}()
	return 0
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:144:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__wg_named(a)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:153:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_defer_result_string__go_named(a string) (r string) {rt.P("fixture.go:161:6 flow_defer_result_string__go_named")
	defer func() {rt.P("fixture.go:162:8 func-lit")
		r += a
	}()
	return ""
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:168:6 ctxGoSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__go_named(a)
	sinkString(r)
	close(ctxDone)
}

func flow_defer_result_string__go() {rt.P("fixture.go:177:6 flow_defer_result_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_defer_result_string__chan_named(a string) (r string) {rt.P("fixture.go:184:6 flow_defer_result_string__chan_named")
	defer func() {rt.P("fixture.go:185:8 func-lit")
		r += a
	}()
	return ""
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:191:6 ctxChanSE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__chan_named(a)
	sinkString(r)
	close(ctxDone)
}

func flow_defer_result_string__chan() {rt.P("fixture.go:201:6 flow_defer_result_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_defer_result_string__wg_named(a string) (r string) {rt.P("fixture.go:210:6 flow_defer_result_string__wg_named")
	defer func() {rt.P("fixture.go:211:8 func-lit")
		r += a
	}()
	return ""
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:217:6 ctxWgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__wg_named(a)
	sinkString(r)
	ctxGroup.Done()
}

func flow_defer_result_string__wg() {rt.P("fixture.go:226:6 flow_defer_result_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_named(a string) (r string) {rt.P("fixture.go:234:6 ctrl_2__go_named")
	defer func() {rt.P("fixture.go:235:8 func-lit")
		r += a
	}()
	return ""
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:241:6 ctxGoSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__go_named(a)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:250:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_named(a string) (r string) {rt.P("fixture.go:257:6 ctrl_2__chan_named")
	defer func() {rt.P("fixture.go:258:8 func-lit")
		r += a
	}()
	return ""
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:264:6 ctxChanSC")
	ctxSrc := <-ctxCh
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__chan_named(a)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:274:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_named(a string) (r string) {rt.P("fixture.go:283:6 ctrl_2__wg_named")
	defer func() {rt.P("fixture.go:284:8 func-lit")
		r += a
	}()
	return ""
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:290:6 ctxWgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__wg_named(a)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:299:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_defer_result__go": flow_defer_result__go,
	"flow_defer_result__chan": flow_defer_result__chan,
	"flow_defer_result__wg": flow_defer_result__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_defer_result_string__go": flow_defer_result_string__go,
	"flow_defer_result_string__chan": flow_defer_result_string__chan,
	"flow_defer_result_string__wg": flow_defer_result_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
