package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:15:6 ctxGoE")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
	close(ctxDone)
}

func flow_select_recv__go() {rt.P("fixture.go:33:6 flow_select_recv__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:40:6 ctxChanE")
	ctxSrc := <-ctxCh
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
	close(ctxDone)
}

func flow_select_recv__chan() {rt.P("fixture.go:59:6 flow_select_recv__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:68:6 ctxWgE")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
	ctxGroup.Done()
}

func flow_select_recv__wg() {rt.P("fixture.go:86:6 flow_select_recv__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:94:6 ctxGoC")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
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

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:119:6 ctxChanC")
	ctxSrc := <-ctxCh
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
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

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:147:6 ctxWgC")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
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

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:173:6 ctxGoSE")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_select_recv_string__go() {rt.P("fixture.go:191:6 flow_select_recv_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:198:6 ctxChanSE")
	ctxSrc := <-ctxCh
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_select_recv_string__chan() {rt.P("fixture.go:217:6 flow_select_recv_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:226:6 ctxWgSE")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_select_recv_string__wg() {rt.P("fixture.go:244:6 flow_select_recv_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:252:6 ctxGoSC")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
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

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:277:6 ctxChanSC")
	ctxSrc := <-ctxCh
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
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

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:305:6 ctxWgSC")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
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
	"flow_select_recv__go": flow_select_recv__go,
	"flow_select_recv__chan": flow_select_recv__chan,
	"flow_select_recv__wg": flow_select_recv__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_select_recv_string__go": flow_select_recv_string__go,
	"flow_select_recv_string__chan": flow_select_recv_string__chan,
	"flow_select_recv_string__wg": flow_select_recv_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
