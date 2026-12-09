package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_lifo__go_store(p *int, v int) {rt.P("fixture.go:15:6 flow_defer_lifo__go_store")
	*p = v
}

func flow_defer_lifo__go_loop(p *int, xs [2]int) {rt.P("fixture.go:19:6 flow_defer_lifo__go_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__go_store(p, xs[i])
	}
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:25:6 ctxGoE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__go_loop(&x, [2]int{a, b})
	sink(x)
	close(ctxDone)
}

func flow_defer_lifo__go() {rt.P("fixture.go:34:6 flow_defer_lifo__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_defer_lifo__chan_store(p *int, v int) {rt.P("fixture.go:41:6 flow_defer_lifo__chan_store")
	*p = v
}

func flow_defer_lifo__chan_loop(p *int, xs [2]int) {rt.P("fixture.go:45:6 flow_defer_lifo__chan_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__chan_store(p, xs[i])
	}
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:51:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__chan_loop(&x, [2]int{a, b})
	sink(x)
	close(ctxDone)
}

func flow_defer_lifo__chan() {rt.P("fixture.go:61:6 flow_defer_lifo__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_defer_lifo__wg_store(p *int, v int) {rt.P("fixture.go:70:6 flow_defer_lifo__wg_store")
	*p = v
}

func flow_defer_lifo__wg_loop(p *int, xs [2]int) {rt.P("fixture.go:74:6 flow_defer_lifo__wg_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__wg_store(p, xs[i])
	}
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:80:6 ctxWgE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__wg_loop(&x, [2]int{a, b})
	sink(x)
	ctxGroup.Done()
}

func flow_defer_lifo__wg() {rt.P("fixture.go:89:6 flow_defer_lifo__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_store(p *int, v int) {rt.P("fixture.go:97:6 ctrl_1__go_store")
	*p = v
}

func ctrl_1__go_loop(p *int, xs [2]int) {rt.P("fixture.go:101:6 ctrl_1__go_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__go_store(p, xs[i])
	}
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:107:6 ctxGoC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__go_loop(&x, [2]int{a, b})
	sink(x)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:116:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_store(p *int, v int) {rt.P("fixture.go:123:6 ctrl_1__chan_store")
	*p = v
}

func ctrl_1__chan_loop(p *int, xs [2]int) {rt.P("fixture.go:127:6 ctrl_1__chan_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__chan_store(p, xs[i])
	}
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:133:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__chan_loop(&x, [2]int{a, b})
	sink(x)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:143:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_store(p *int, v int) {rt.P("fixture.go:152:6 ctrl_1__wg_store")
	*p = v
}

func ctrl_1__wg_loop(p *int, xs [2]int) {rt.P("fixture.go:156:6 ctrl_1__wg_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__wg_store(p, xs[i])
	}
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:162:6 ctxWgC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__wg_loop(&x, [2]int{a, b})
	sink(x)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:171:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_defer_lifo_string__go_store(p *string, v string) {rt.P("fixture.go:179:6 flow_defer_lifo_string__go_store")
	*p = v
}

func flow_defer_lifo_string__go_loop(p *string, xs [2]string) {rt.P("fixture.go:183:6 flow_defer_lifo_string__go_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__go_store(p, xs[i])
	}
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:189:6 ctxGoSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__go_loop(&x, [2]string{a, b})
	sinkString(x)
	close(ctxDone)
}

func flow_defer_lifo_string__go() {rt.P("fixture.go:198:6 flow_defer_lifo_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_defer_lifo_string__chan_store(p *string, v string) {rt.P("fixture.go:205:6 flow_defer_lifo_string__chan_store")
	*p = v
}

func flow_defer_lifo_string__chan_loop(p *string, xs [2]string) {rt.P("fixture.go:209:6 flow_defer_lifo_string__chan_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__chan_store(p, xs[i])
	}
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:215:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__chan_loop(&x, [2]string{a, b})
	sinkString(x)
	close(ctxDone)
}

func flow_defer_lifo_string__chan() {rt.P("fixture.go:225:6 flow_defer_lifo_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_defer_lifo_string__wg_store(p *string, v string) {rt.P("fixture.go:234:6 flow_defer_lifo_string__wg_store")
	*p = v
}

func flow_defer_lifo_string__wg_loop(p *string, xs [2]string) {rt.P("fixture.go:238:6 flow_defer_lifo_string__wg_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__wg_store(p, xs[i])
	}
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:244:6 ctxWgSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__wg_loop(&x, [2]string{a, b})
	sinkString(x)
	ctxGroup.Done()
}

func flow_defer_lifo_string__wg() {rt.P("fixture.go:253:6 flow_defer_lifo_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_store(p *string, v string) {rt.P("fixture.go:261:6 ctrl_2__go_store")
	*p = v
}

func ctrl_2__go_loop(p *string, xs [2]string) {rt.P("fixture.go:265:6 ctrl_2__go_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__go_store(p, xs[i])
	}
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:271:6 ctxGoSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__go_loop(&x, [2]string{a, b})
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:280:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_store(p *string, v string) {rt.P("fixture.go:287:6 ctrl_2__chan_store")
	*p = v
}

func ctrl_2__chan_loop(p *string, xs [2]string) {rt.P("fixture.go:291:6 ctrl_2__chan_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__chan_store(p, xs[i])
	}
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:297:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__chan_loop(&x, [2]string{a, b})
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:307:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_store(p *string, v string) {rt.P("fixture.go:316:6 ctrl_2__wg_store")
	*p = v
}

func ctrl_2__wg_loop(p *string, xs [2]string) {rt.P("fixture.go:320:6 ctrl_2__wg_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__wg_store(p, xs[i])
	}
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:326:6 ctxWgSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__wg_loop(&x, [2]string{a, b})
	sinkString(x)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:335:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_defer_lifo__go": flow_defer_lifo__go,
	"flow_defer_lifo__chan": flow_defer_lifo__chan,
	"flow_defer_lifo__wg": flow_defer_lifo__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_defer_lifo_string__go": flow_defer_lifo_string__go,
	"flow_defer_lifo_string__chan": flow_defer_lifo_string__chan,
	"flow_defer_lifo_string__wg": flow_defer_lifo_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
