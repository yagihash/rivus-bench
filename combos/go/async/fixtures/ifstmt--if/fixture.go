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
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
	close(ctxDone)
}

func flow_if_then__go() {rt.P("fixture.go:27:6 flow_if_then__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:34:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
	close(ctxDone)
}

func flow_if_then__chan() {rt.P("fixture.go:47:6 flow_if_then__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:56:6 ctxWgE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
	ctxGroup.Done()
}

func flow_if_then__wg() {rt.P("fixture.go:68:6 flow_if_then__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:76:6 ctxGoI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
	close(ctxDone)
}

func flow_if_cond__go() {rt.P("fixture.go:88:6 flow_if_cond__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:95:6 ctxChanI")
	ctxSrc := <-ctxCh
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
	close(ctxDone)
}

func flow_if_cond__chan() {rt.P("fixture.go:108:6 flow_if_cond__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:117:6 ctxWgI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
	ctxGroup.Done()
}

func flow_if_cond__wg() {rt.P("fixture.go:129:6 flow_if_cond__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:137:6 ctxGoC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:149:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:156:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:169:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:178:6 ctxWgC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:190:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:198:6 ctxGoSE")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
	close(ctxDone)
}

func flow_if_then_string__go() {rt.P("fixture.go:210:6 flow_if_then_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:217:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
	close(ctxDone)
}

func flow_if_then_string__chan() {rt.P("fixture.go:230:6 flow_if_then_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:239:6 ctxWgSE")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
	ctxGroup.Done()
}

func flow_if_then_string__wg() {rt.P("fixture.go:251:6 flow_if_then_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:259:6 ctxGoSC")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:271:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:278:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:291:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:300:6 ctxWgSC")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:312:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_if_then__go": flow_if_then__go,
	"flow_if_then__chan": flow_if_then__chan,
	"flow_if_then__wg": flow_if_then__wg,
	"flow_if_cond__go": flow_if_cond__go,
	"flow_if_cond__chan": flow_if_cond__chan,
	"flow_if_cond__wg": flow_if_cond__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_if_then_string__go": flow_if_then_string__go,
	"flow_if_then_string__chan": flow_if_then_string__chan,
	"flow_if_then_string__wg": flow_if_then_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
