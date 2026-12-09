package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

var flowCalls int

func flowIdx() int {rt.P("fixture.go:17:6 flowIdx")
	flowCalls++
	return 0
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:22:6 ctxGoE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
	close(ctxDone)
}

func flow_step_once__go() {rt.P("fixture.go:32:6 flow_step_once__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:39:6 ctxChanE")
	ctxSrc := <-ctxCh
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
	close(ctxDone)
}

func flow_step_once__chan() {rt.P("fixture.go:50:6 flow_step_once__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:59:6 ctxWgE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
	ctxGroup.Done()
}

func flow_step_once__wg() {rt.P("fixture.go:69:6 flow_step_once__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:77:6 ctxGoC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:87:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:94:6 ctxChanC")
	ctxSrc := <-ctxCh
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:105:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:114:6 ctxWgC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:124:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_step_once__go": flow_step_once__go,
	"flow_step_once__chan": flow_step_once__chan,
	"flow_step_once__wg": flow_step_once__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
