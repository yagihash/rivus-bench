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
	_ = y
	p := &x
	(*p)++
	sink(x)
	close(ctxDone)
}

func flow_step_deref__go() {rt.P("fixture.go:25:6 flow_step_deref__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:32:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
	close(ctxDone)
}

func flow_step_deref__chan() {rt.P("fixture.go:43:6 flow_step_deref__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:52:6 ctxWgE")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
	ctxGroup.Done()
}

func flow_step_deref__wg() {rt.P("fixture.go:62:6 flow_step_deref__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:70:6 ctxGoC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:80:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:87:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:98:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:107:6 ctxWgC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:117:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_step_deref__go": flow_step_deref__go,
	"flow_step_deref__chan": flow_step_deref__chan,
	"flow_step_deref__wg": flow_step_deref__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
