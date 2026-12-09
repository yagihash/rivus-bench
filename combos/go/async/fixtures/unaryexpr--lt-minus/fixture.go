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
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
	close(ctxDone)
}

func flow_recv_first__go() {rt.P("fixture.go:36:6 flow_recv_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:43:6 ctxChanE")
	ctxSrc := <-ctxCh
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
	close(ctxDone)
}

func flow_recv_first__chan() {rt.P("fixture.go:65:6 flow_recv_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:74:6 ctxWgE")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
	ctxGroup.Done()
}

func flow_recv_first__wg() {rt.P("fixture.go:95:6 flow_recv_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:103:6 ctxGoC")
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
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

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:131:6 ctxChanC")
	ctxSrc := <-ctxCh
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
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

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:162:6 ctxWgC")
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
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

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:191:6 ctxGoSE")
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_recv_first_string__go() {rt.P("fixture.go:212:6 flow_recv_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:219:6 ctxChanSE")
	ctxSrc := <-ctxCh
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_recv_first_string__chan() {rt.P("fixture.go:241:6 flow_recv_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:250:6 ctxWgSE")
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_recv_first_string__wg() {rt.P("fixture.go:271:6 flow_recv_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:279:6 ctxGoSC")
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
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

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:307:6 ctxChanSC")
	ctxSrc := <-ctxCh
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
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

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:338:6 ctxWgSC")
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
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
	"flow_recv_first__go": flow_recv_first__go,
	"flow_recv_first__chan": flow_recv_first__chan,
	"flow_recv_first__wg": flow_recv_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_recv_first_string__go": flow_recv_first_string__go,
	"flow_recv_first_string__chan": flow_recv_first_string__chan,
	"flow_recv_first_string__wg": flow_recv_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
