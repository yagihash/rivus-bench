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
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
	close(ctxDone)
}

func flow_step_elem__go() {rt.P("fixture.go:24:6 flow_step_elem__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:31:6 ctxChanE")
	ctxSrc := <-ctxCh
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
	close(ctxDone)
}

func flow_step_elem__chan() {rt.P("fixture.go:41:6 flow_step_elem__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:50:6 ctxWgE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
	ctxGroup.Done()
}

func flow_step_elem__wg() {rt.P("fixture.go:59:6 flow_step_elem__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:67:6 ctxGoC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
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
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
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
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:111:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_step_elem__go": flow_step_elem__go,
	"flow_step_elem__chan": flow_step_elem__chan,
	"flow_step_elem__wg": flow_step_elem__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
