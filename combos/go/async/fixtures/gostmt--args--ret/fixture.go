package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_args_at_statement__go(ch chan int, v int) {rt.P("fixture.go:15:6 flowSendflow_go_args_at_statement__go")
	ch <- v
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:19:6 ctxGoE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__go(ch, a)
	a = 20
	r := <-ch
	ctxRes <- r
}

func flow_go_args_at_statement__go() {rt.P("fixture.go:28:6 flow_go_args_at_statement__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__chan(ch chan int, v int) {rt.P("fixture.go:36:6 flowSendflow_go_args_at_statement__chan")
	ch <- v
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:40:6 ctxChanE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__chan(ch, a)
	a = 20
	r := <-ch
	ctxCh <- r
}

func flow_go_args_at_statement__chan() {rt.P("fixture.go:49:6 flow_go_args_at_statement__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__wg(ch chan int, v int) {rt.P("fixture.go:57:6 flowSendflow_go_args_at_statement__wg")
	ch <- v
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:61:6 ctxWgE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__wg(ch, a)
	a = 20
	r := <-ch
	*ctxOut = r
	ctxGroup.Done()
}

func flow_go_args_at_statement__wg() {rt.P("fixture.go:71:6 flow_go_args_at_statement__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowSendctrl_1__go(ch chan int, v int) {rt.P("fixture.go:82:6 flowSendctrl_1__go")
	ch <- v
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:86:6 ctxGoC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__go(ch, a)
	a = ctxSrc
	r := <-ch
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:95:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowSendctrl_1__chan(ch chan int, v int) {rt.P("fixture.go:103:6 flowSendctrl_1__chan")
	ch <- v
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:107:6 ctxChanC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__chan(ch, a)
	a = ctxSrc
	r := <-ch
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:116:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowSendctrl_1__wg(ch chan int, v int) {rt.P("fixture.go:124:6 flowSendctrl_1__wg")
	ch <- v
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:128:6 ctxWgC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__wg(ch, a)
	a = ctxSrc
	r := <-ch
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:138:6 ctrl_1__wg")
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
	"flow_go_args_at_statement__go": flow_go_args_at_statement__go,
	"flow_go_args_at_statement__chan": flow_go_args_at_statement__chan,
	"flow_go_args_at_statement__wg": flow_go_args_at_statement__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
