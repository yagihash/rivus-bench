package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_call__go(ch chan int, v int) {rt.P("fixture.go:15:6 flowSendflow_go_call__go")
	ch <- v
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:19:6 ctxGoE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__go(ch, a)
	r := <-ch
	ctxRes <- r
}

func flow_go_call__go() {rt.P("fixture.go:29:6 flow_go_call__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSendflow_go_call__chan(ch chan int, v int) {rt.P("fixture.go:37:6 flowSendflow_go_call__chan")
	ch <- v
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:41:6 ctxChanE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__chan(ch, a)
	r := <-ch
	ctxCh <- r
}

func flow_go_call__chan() {rt.P("fixture.go:51:6 flow_go_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSendflow_go_call__wg(ch chan int, v int) {rt.P("fixture.go:59:6 flowSendflow_go_call__wg")
	ch <- v
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:63:6 ctxWgE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__wg(ch, a)
	r := <-ch
	*ctxOut = r
	ctxGroup.Done()
}

func flow_go_call__wg() {rt.P("fixture.go:74:6 flow_go_call__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowSendctrl_1__go(ch chan int, v int) {rt.P("fixture.go:85:6 flowSendctrl_1__go")
	ch <- v
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:89:6 ctxGoC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__go(ch, a)
	r := <-ch
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:99:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSendctrl_1__chan(ch chan int, v int) {rt.P("fixture.go:107:6 flowSendctrl_1__chan")
	ch <- v
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:111:6 ctxChanC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__chan(ch, a)
	r := <-ch
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:121:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSendctrl_1__wg(ch chan int, v int) {rt.P("fixture.go:129:6 flowSendctrl_1__wg")
	ch <- v
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:133:6 ctxWgC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__wg(ch, a)
	r := <-ch
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:144:6 ctrl_1__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_go_call__go": flow_go_call__go,
	"flow_go_call__chan": flow_go_call__chan,
	"flow_go_call__wg": flow_go_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
