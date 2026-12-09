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
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
	close(ctxDone)
}

func flow_read_first__go() {rt.P("fixture.go:29:6 flow_read_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:36:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
	close(ctxDone)
}

func flow_read_first__chan() {rt.P("fixture.go:51:6 flow_read_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:60:6 ctxWgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
	ctxGroup.Done()
}

func flow_read_first__wg() {rt.P("fixture.go:74:6 flow_read_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:82:6 ctxGoC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:96:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:103:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:118:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:127:6 ctxWgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:141:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:149:6 ctxGoSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
	close(ctxDone)
}

func flow_read_first_string__go() {rt.P("fixture.go:163:6 flow_read_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:170:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
	close(ctxDone)
}

func flow_read_first_string__chan() {rt.P("fixture.go:185:6 flow_read_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:194:6 ctxWgSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
	ctxGroup.Done()
}

func flow_read_first_string__wg() {rt.P("fixture.go:208:6 flow_read_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:216:6 ctxGoSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:230:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:237:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:252:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:261:6 ctxWgSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:275:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_read_first__go": flow_read_first__go,
	"flow_read_first__chan": flow_read_first__chan,
	"flow_read_first__wg": flow_read_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_read_first_string__go": flow_read_first_string__go,
	"flow_read_first_string__chan": flow_read_first_string__chan,
	"flow_read_first_string__wg": flow_read_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
