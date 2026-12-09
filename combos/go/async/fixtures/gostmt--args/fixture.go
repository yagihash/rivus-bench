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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:19:6 ctxGoE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__go(ch, a)
	a = 20
	r := <-ch
	sink(r)
	close(ctxDone)
}

func flow_go_args_at_statement__go() {rt.P("fixture.go:29:6 flow_go_args_at_statement__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowSendflow_go_args_at_statement__chan(ch chan int, v int) {rt.P("fixture.go:36:6 flowSendflow_go_args_at_statement__chan")
	ch <- v
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:40:6 ctxChanE")
	ctxSrc := <-ctxCh
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__chan(ch, a)
	a = 20
	r := <-ch
	sink(r)
	close(ctxDone)
}

func flow_go_args_at_statement__chan() {rt.P("fixture.go:51:6 flow_go_args_at_statement__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSendflow_go_args_at_statement__wg(ch chan int, v int) {rt.P("fixture.go:60:6 flowSendflow_go_args_at_statement__wg")
	ch <- v
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:64:6 ctxWgE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__wg(ch, a)
	a = 20
	r := <-ch
	sink(r)
	ctxGroup.Done()
}

func flow_go_args_at_statement__wg() {rt.P("fixture.go:74:6 flow_go_args_at_statement__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSendctrl_1__go(ch chan int, v int) {rt.P("fixture.go:82:6 flowSendctrl_1__go")
	ch <- v
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:86:6 ctxGoC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__go(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:96:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowSendctrl_1__chan(ch chan int, v int) {rt.P("fixture.go:103:6 flowSendctrl_1__chan")
	ch <- v
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:107:6 ctxChanC")
	ctxSrc := <-ctxCh
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__chan(ch, a)
	a = ctxSrc
	r := <-ch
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

func flowSendctrl_1__wg(ch chan int, v int) {rt.P("fixture.go:127:6 flowSendctrl_1__wg")
	ch <- v
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:131:6 ctxWgC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__wg(ch, a)
	a = ctxSrc
	r := <-ch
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

func flowSendflow_go_args_at_statement_string__go(ch chan string, v string) {rt.P("fixture.go:149:6 flowSendflow_go_args_at_statement_string__go")
	ch <- v
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:153:6 ctxGoSE")
	ch := make(chan string)
	a := ctxSrc
	go flowSendflow_go_args_at_statement_string__go(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
	close(ctxDone)
}

func flow_go_args_at_statement_string__go() {rt.P("fixture.go:163:6 flow_go_args_at_statement_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowSendflow_go_args_at_statement_string__chan(ch chan string, v string) {rt.P("fixture.go:170:6 flowSendflow_go_args_at_statement_string__chan")
	ch <- v
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:174:6 ctxChanSE")
	ctxSrc := <-ctxCh
	ch := make(chan string)
	a := ctxSrc
	go flowSendflow_go_args_at_statement_string__chan(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
	close(ctxDone)
}

func flow_go_args_at_statement_string__chan() {rt.P("fixture.go:185:6 flow_go_args_at_statement_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowSendflow_go_args_at_statement_string__wg(ch chan string, v string) {rt.P("fixture.go:194:6 flowSendflow_go_args_at_statement_string__wg")
	ch <- v
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:198:6 ctxWgSE")
	ch := make(chan string)
	a := ctxSrc
	go flowSendflow_go_args_at_statement_string__wg(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
	ctxGroup.Done()
}

func flow_go_args_at_statement_string__wg() {rt.P("fixture.go:208:6 flow_go_args_at_statement_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowSendctrl_2__go(ch chan string, v string) {rt.P("fixture.go:216:6 flowSendctrl_2__go")
	ch <- v
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:220:6 ctxGoSC")
	ch := make(chan string)
	a := "c10"
	go flowSendctrl_2__go(ch, a)
	a = ctxSrc
	r := <-ch
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:230:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowSendctrl_2__chan(ch chan string, v string) {rt.P("fixture.go:237:6 flowSendctrl_2__chan")
	ch <- v
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:241:6 ctxChanSC")
	ctxSrc := <-ctxCh
	ch := make(chan string)
	a := "c10"
	go flowSendctrl_2__chan(ch, a)
	a = ctxSrc
	r := <-ch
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

func flowSendctrl_2__wg(ch chan string, v string) {rt.P("fixture.go:261:6 flowSendctrl_2__wg")
	ch <- v
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:265:6 ctxWgSC")
	ch := make(chan string)
	a := "c10"
	go flowSendctrl_2__wg(ch, a)
	a = ctxSrc
	r := <-ch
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
	"flow_go_args_at_statement__go": flow_go_args_at_statement__go,
	"flow_go_args_at_statement__chan": flow_go_args_at_statement__chan,
	"flow_go_args_at_statement__wg": flow_go_args_at_statement__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_go_args_at_statement_string__go": flow_go_args_at_statement_string__go,
	"flow_go_args_at_statement_string__chan": flow_go_args_at_statement_string__chan,
	"flow_go_args_at_statement_string__wg": flow_go_args_at_statement_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
