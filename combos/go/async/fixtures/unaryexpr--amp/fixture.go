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
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
	close(ctxDone)
}

func flow_amp_alias__go() {rt.P("fixture.go:24:6 flow_amp_alias__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:31:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
	close(ctxDone)
}

func flow_amp_alias__chan() {rt.P("fixture.go:41:6 flow_amp_alias__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:50:6 ctxWgE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
	ctxGroup.Done()
}

func flow_amp_alias__wg() {rt.P("fixture.go:59:6 flow_amp_alias__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:67:6 ctxGoC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:76:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:83:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:93:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:102:6 ctxWgC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:111:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:119:6 ctxGoSE")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
	close(ctxDone)
}

func flow_amp_alias_string__go() {rt.P("fixture.go:128:6 flow_amp_alias_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:135:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
	close(ctxDone)
}

func flow_amp_alias_string__chan() {rt.P("fixture.go:145:6 flow_amp_alias_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:154:6 ctxWgSE")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
	ctxGroup.Done()
}

func flow_amp_alias_string__wg() {rt.P("fixture.go:163:6 flow_amp_alias_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:171:6 ctxGoSC")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:180:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:187:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:197:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:206:6 ctxWgSC")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:215:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_amp_alias__go": flow_amp_alias__go,
	"flow_amp_alias__chan": flow_amp_alias__chan,
	"flow_amp_alias__wg": flow_amp_alias__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_amp_alias_string__go": flow_amp_alias_string__go,
	"flow_amp_alias_string__chan": flow_amp_alias_string__chan,
	"flow_amp_alias_string__wg": flow_amp_alias_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
