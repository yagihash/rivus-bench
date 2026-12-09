package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff__go_recv(ch chan int, done chan int) {rt.P("fixture.go:15:6 flow_handoff__go_recv")
	v := <-ch
	done <- v
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:20:6 ctxGoE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__go_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
	close(ctxDone)
}

func flow_handoff__go() {rt.P("fixture.go:35:6 flow_handoff__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_handoff__chan_recv(ch chan int, done chan int) {rt.P("fixture.go:42:6 flow_handoff__chan_recv")
	v := <-ch
	done <- v
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:47:6 ctxChanE")
	ctxSrc := <-ctxCh
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__chan_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
	close(ctxDone)
}

func flow_handoff__chan() {rt.P("fixture.go:63:6 flow_handoff__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_handoff__wg_recv(ch chan int, done chan int) {rt.P("fixture.go:72:6 flow_handoff__wg_recv")
	v := <-ch
	done <- v
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:77:6 ctxWgE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__wg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
	ctxGroup.Done()
}

func flow_handoff__wg() {rt.P("fixture.go:92:6 flow_handoff__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_recv(ch chan int, done chan int) {rt.P("fixture.go:100:6 ctrl_1__go_recv")
	v := <-ch
	done <- v
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:105:6 ctxGoC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__go_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:120:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_recv(ch chan int, done chan int) {rt.P("fixture.go:127:6 ctrl_1__chan_recv")
	v := <-ch
	done <- v
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:132:6 ctxChanC")
	ctxSrc := <-ctxCh
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__chan_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:148:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_recv(ch chan int, done chan int) {rt.P("fixture.go:157:6 ctrl_1__wg_recv")
	v := <-ch
	done <- v
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:162:6 ctxWgC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__wg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:177:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_handoff_string__go_recv(ch chan string, done chan string) {rt.P("fixture.go:185:6 flow_handoff_string__go_recv")
	v := <-ch
	done <- v
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:190:6 ctxGoSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__go_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
	close(ctxDone)
}

func flow_handoff_string__go() {rt.P("fixture.go:205:6 flow_handoff_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_handoff_string__chan_recv(ch chan string, done chan string) {rt.P("fixture.go:212:6 flow_handoff_string__chan_recv")
	v := <-ch
	done <- v
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:217:6 ctxChanSE")
	ctxSrc := <-ctxCh
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__chan_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
	close(ctxDone)
}

func flow_handoff_string__chan() {rt.P("fixture.go:233:6 flow_handoff_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_handoff_string__wg_recv(ch chan string, done chan string) {rt.P("fixture.go:242:6 flow_handoff_string__wg_recv")
	v := <-ch
	done <- v
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:247:6 ctxWgSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__wg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
	ctxGroup.Done()
}

func flow_handoff_string__wg() {rt.P("fixture.go:262:6 flow_handoff_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_recv(ch chan string, done chan string) {rt.P("fixture.go:270:6 ctrl_2__go_recv")
	v := <-ch
	done <- v
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:275:6 ctxGoSC")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__go_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:290:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_recv(ch chan string, done chan string) {rt.P("fixture.go:297:6 ctrl_2__chan_recv")
	v := <-ch
	done <- v
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:302:6 ctxChanSC")
	ctxSrc := <-ctxCh
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__chan_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:318:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_recv(ch chan string, done chan string) {rt.P("fixture.go:327:6 ctrl_2__wg_recv")
	v := <-ch
	done <- v
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:332:6 ctxWgSC")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__wg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:347:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_handoff__go": flow_handoff__go,
	"flow_handoff__chan": flow_handoff__chan,
	"flow_handoff__wg": flow_handoff__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_handoff_string__go": flow_handoff_string__go,
	"flow_handoff_string__chan": flow_handoff_string__chan,
	"flow_handoff_string__wg": flow_handoff_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
