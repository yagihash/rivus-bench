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
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_init_then__go() {rt.P("fixture.go:28:6 flow_init_then__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:35:6 ctxChanE")
	ctxSrc := <-ctxCh
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_init_then__chan() {rt.P("fixture.go:49:6 flow_init_then__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:58:6 ctxWgE")
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
	ctxGroup.Done()
}

func flow_init_then__wg() {rt.P("fixture.go:71:6 flow_init_then__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:79:6 ctxGoI")
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_init_cond__go() {rt.P("fixture.go:92:6 flow_init_cond__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:99:6 ctxChanI")
	ctxSrc := <-ctxCh
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_init_cond__chan() {rt.P("fixture.go:113:6 flow_init_cond__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:122:6 ctxWgI")
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
	ctxGroup.Done()
}

func flow_init_cond__wg() {rt.P("fixture.go:135:6 flow_init_cond__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:143:6 ctxGoC")
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:156:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:163:6 ctxChanC")
	ctxSrc := <-ctxCh
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:177:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:186:6 ctxWgC")
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:199:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:207:6 ctxGoSE")
	u := "c40"
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_init_then_string__go() {rt.P("fixture.go:220:6 flow_init_then_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:227:6 ctxChanSE")
	ctxSrc := <-ctxCh
	u := "c40"
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_init_then_string__chan() {rt.P("fixture.go:241:6 flow_init_then_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:250:6 ctxWgSE")
	u := "c40"
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = "c20"
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_init_then_string__wg() {rt.P("fixture.go:263:6 flow_init_then_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:271:6 ctxGoSC")
	u := ctxSrc
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:284:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:291:6 ctxChanSC")
	ctxSrc := <-ctxCh
	u := ctxSrc
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:305:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:314:6 ctxWgSC")
	u := ctxSrc
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:327:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_init_then__go": flow_init_then__go,
	"flow_init_then__chan": flow_init_then__chan,
	"flow_init_then__wg": flow_init_then__wg,
	"flow_init_cond__go": flow_init_cond__go,
	"flow_init_cond__chan": flow_init_cond__chan,
	"flow_init_cond__wg": flow_init_cond__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_init_then_string__go": flow_init_then_string__go,
	"flow_init_then_string__chan": flow_init_then_string__chan,
	"flow_init_then_string__wg": flow_init_then_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
