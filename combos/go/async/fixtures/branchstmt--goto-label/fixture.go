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
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	close(ctxDone)
}

func flow_goto_not_taken__go() {rt.P("fixture.go:30:6 flow_goto_not_taken__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:37:6 ctxChanE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	close(ctxDone)
}

func flow_goto_not_taken__chan() {rt.P("fixture.go:53:6 flow_goto_not_taken__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:62:6 ctxWgE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	ctxGroup.Done()
}

func flow_goto_not_taken__wg() {rt.P("fixture.go:77:6 flow_goto_not_taken__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:85:6 ctxGoI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	close(ctxDone)
}

func flow_goto_cond__go() {rt.P("fixture.go:100:6 flow_goto_cond__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:107:6 ctxChanI")
	ctxSrc := <-ctxCh
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	close(ctxDone)
}

func flow_goto_cond__chan() {rt.P("fixture.go:123:6 flow_goto_cond__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:132:6 ctxWgI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	ctxGroup.Done()
}

func flow_goto_cond__wg() {rt.P("fixture.go:147:6 flow_goto_cond__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:155:6 ctxGoC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:170:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:177:6 ctxChanC")
	ctxSrc := <-ctxCh
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:193:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:202:6 ctxWgC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:217:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:225:6 ctxGoSE")
	a := ctxSrc
	c := 30
	u := "c40"
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
	close(ctxDone)
}

func flow_goto_not_taken_string__go() {rt.P("fixture.go:240:6 flow_goto_not_taken_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:247:6 ctxChanSE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	c := 30
	u := "c40"
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
	close(ctxDone)
}

func flow_goto_not_taken_string__chan() {rt.P("fixture.go:263:6 flow_goto_not_taken_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:272:6 ctxWgSE")
	a := ctxSrc
	c := 30
	u := "c40"
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
	ctxGroup.Done()
}

func flow_goto_not_taken_string__wg() {rt.P("fixture.go:287:6 flow_goto_not_taken_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:295:6 ctxGoSC")
	a := "c10"
	c := 30
	u := ctxSrc
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:310:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:317:6 ctxChanSC")
	ctxSrc := <-ctxCh
	a := "c10"
	c := 30
	u := ctxSrc
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:333:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:342:6 ctxWgSC")
	a := "c10"
	c := 30
	u := ctxSrc
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:357:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_goto_not_taken__go": flow_goto_not_taken__go,
	"flow_goto_not_taken__chan": flow_goto_not_taken__chan,
	"flow_goto_not_taken__wg": flow_goto_not_taken__wg,
	"flow_goto_cond__go": flow_goto_cond__go,
	"flow_goto_cond__chan": flow_goto_cond__chan,
	"flow_goto_cond__wg": flow_goto_cond__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_goto_not_taken_string__go": flow_goto_not_taken_string__go,
	"flow_goto_not_taken_string__chan": flow_goto_not_taken_string__chan,
	"flow_goto_not_taken_string__wg": flow_goto_not_taken_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
