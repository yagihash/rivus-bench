package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_call__go_store(p *int, v int) {rt.P("fixture.go:15:6 flow_defer_call__go_store")
	*p = v
}

func flow_defer_call__go_run(p *int, v int) {rt.P("fixture.go:19:6 flow_defer_call__go_run")
	defer flow_defer_call__go_store(p, v)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:23:6 ctxGoE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__go_run(&x, a)
	sink(x)
	close(ctxDone)
}

func flow_defer_call__go() {rt.P("fixture.go:33:6 flow_defer_call__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_defer_call__chan_store(p *int, v int) {rt.P("fixture.go:40:6 flow_defer_call__chan_store")
	*p = v
}

func flow_defer_call__chan_run(p *int, v int) {rt.P("fixture.go:44:6 flow_defer_call__chan_run")
	defer flow_defer_call__chan_store(p, v)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:48:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__chan_run(&x, a)
	sink(x)
	close(ctxDone)
}

func flow_defer_call__chan() {rt.P("fixture.go:59:6 flow_defer_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_defer_call__wg_store(p *int, v int) {rt.P("fixture.go:68:6 flow_defer_call__wg_store")
	*p = v
}

func flow_defer_call__wg_run(p *int, v int) {rt.P("fixture.go:72:6 flow_defer_call__wg_run")
	defer flow_defer_call__wg_store(p, v)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:76:6 ctxWgE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__wg_run(&x, a)
	sink(x)
	ctxGroup.Done()
}

func flow_defer_call__wg() {rt.P("fixture.go:86:6 flow_defer_call__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_store(p *int, v int) {rt.P("fixture.go:94:6 ctrl_1__go_store")
	*p = v
}

func ctrl_1__go_run(p *int, v int) {rt.P("fixture.go:98:6 ctrl_1__go_run")
	defer ctrl_1__go_store(p, v)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:102:6 ctxGoC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__go_run(&x, a)
	sink(x)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:112:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_store(p *int, v int) {rt.P("fixture.go:119:6 ctrl_1__chan_store")
	*p = v
}

func ctrl_1__chan_run(p *int, v int) {rt.P("fixture.go:123:6 ctrl_1__chan_run")
	defer ctrl_1__chan_store(p, v)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:127:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__chan_run(&x, a)
	sink(x)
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

func ctrl_1__wg_store(p *int, v int) {rt.P("fixture.go:147:6 ctrl_1__wg_store")
	*p = v
}

func ctrl_1__wg_run(p *int, v int) {rt.P("fixture.go:151:6 ctrl_1__wg_run")
	defer ctrl_1__wg_store(p, v)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:155:6 ctxWgC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__wg_run(&x, a)
	sink(x)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:165:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_defer_call_string__go_store(p *string, v string) {rt.P("fixture.go:173:6 flow_defer_call_string__go_store")
	*p = v
}

func flow_defer_call_string__go_run(p *string, v string) {rt.P("fixture.go:177:6 flow_defer_call_string__go_run")
	defer flow_defer_call_string__go_store(p, v)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:181:6 ctxGoSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__go_run(&x, a)
	sinkString(x)
	close(ctxDone)
}

func flow_defer_call_string__go() {rt.P("fixture.go:191:6 flow_defer_call_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_defer_call_string__chan_store(p *string, v string) {rt.P("fixture.go:198:6 flow_defer_call_string__chan_store")
	*p = v
}

func flow_defer_call_string__chan_run(p *string, v string) {rt.P("fixture.go:202:6 flow_defer_call_string__chan_run")
	defer flow_defer_call_string__chan_store(p, v)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:206:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__chan_run(&x, a)
	sinkString(x)
	close(ctxDone)
}

func flow_defer_call_string__chan() {rt.P("fixture.go:217:6 flow_defer_call_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_defer_call_string__wg_store(p *string, v string) {rt.P("fixture.go:226:6 flow_defer_call_string__wg_store")
	*p = v
}

func flow_defer_call_string__wg_run(p *string, v string) {rt.P("fixture.go:230:6 flow_defer_call_string__wg_run")
	defer flow_defer_call_string__wg_store(p, v)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:234:6 ctxWgSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__wg_run(&x, a)
	sinkString(x)
	ctxGroup.Done()
}

func flow_defer_call_string__wg() {rt.P("fixture.go:244:6 flow_defer_call_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_store(p *string, v string) {rt.P("fixture.go:252:6 ctrl_2__go_store")
	*p = v
}

func ctrl_2__go_run(p *string, v string) {rt.P("fixture.go:256:6 ctrl_2__go_run")
	defer ctrl_2__go_store(p, v)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:260:6 ctxGoSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__go_run(&x, a)
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:270:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_store(p *string, v string) {rt.P("fixture.go:277:6 ctrl_2__chan_store")
	*p = v
}

func ctrl_2__chan_run(p *string, v string) {rt.P("fixture.go:281:6 ctrl_2__chan_run")
	defer ctrl_2__chan_store(p, v)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:285:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__chan_run(&x, a)
	sinkString(x)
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

func ctrl_2__wg_store(p *string, v string) {rt.P("fixture.go:305:6 ctrl_2__wg_store")
	*p = v
}

func ctrl_2__wg_run(p *string, v string) {rt.P("fixture.go:309:6 ctrl_2__wg_run")
	defer ctrl_2__wg_store(p, v)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:313:6 ctxWgSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__wg_run(&x, a)
	sinkString(x)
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
	"flow_defer_call__go": flow_defer_call__go,
	"flow_defer_call__chan": flow_defer_call__chan,
	"flow_defer_call__wg": flow_defer_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_defer_call_string__go": flow_defer_call_string__go,
	"flow_defer_call_string__chan": flow_defer_call_string__chan,
	"flow_defer_call_string__wg": flow_defer_call_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
