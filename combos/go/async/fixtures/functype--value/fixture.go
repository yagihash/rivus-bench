package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call__go_keep(n int) int {rt.P("fixture.go:15:6 flow_value_call__go_keep")
	return n
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:19:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__go_keep
	r := f(x)
	sink(r)
	close(ctxDone)
}

func flow_value_call__go() {rt.P("fixture.go:29:6 flow_value_call__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_value_call__chan_keep(n int) int {rt.P("fixture.go:36:6 flow_value_call__chan_keep")
	return n
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:40:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__chan_keep
	r := f(x)
	sink(r)
	close(ctxDone)
}

func flow_value_call__chan() {rt.P("fixture.go:51:6 flow_value_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_value_call__wg_keep(n int) int {rt.P("fixture.go:60:6 flow_value_call__wg_keep")
	return n
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:64:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__wg_keep
	r := f(x)
	sink(r)
	ctxGroup.Done()
}

func flow_value_call__wg() {rt.P("fixture.go:74:6 flow_value_call__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_keep(n int) int {rt.P("fixture.go:82:6 ctrl_1__go_keep")
	return n
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:86:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__go_keep
	r := f(x)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:96:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_keep(n int) int {rt.P("fixture.go:103:6 ctrl_1__chan_keep")
	return n
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:107:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__chan_keep
	r := f(x)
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

func ctrl_1__wg_keep(n int) int {rt.P("fixture.go:127:6 ctrl_1__wg_keep")
	return n
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:131:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__wg_keep
	r := f(x)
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

func flow_value_call_string__go_keep(n string) string {rt.P("fixture.go:149:6 flow_value_call_string__go_keep")
	return n
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:153:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__go_keep
	r := f(x)
	sinkString(r)
	close(ctxDone)
}

func flow_value_call_string__go() {rt.P("fixture.go:163:6 flow_value_call_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_value_call_string__chan_keep(n string) string {rt.P("fixture.go:170:6 flow_value_call_string__chan_keep")
	return n
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:174:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__chan_keep
	r := f(x)
	sinkString(r)
	close(ctxDone)
}

func flow_value_call_string__chan() {rt.P("fixture.go:185:6 flow_value_call_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_value_call_string__wg_keep(n string) string {rt.P("fixture.go:194:6 flow_value_call_string__wg_keep")
	return n
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:198:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__wg_keep
	r := f(x)
	sinkString(r)
	ctxGroup.Done()
}

func flow_value_call_string__wg() {rt.P("fixture.go:208:6 flow_value_call_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_keep(n string) string {rt.P("fixture.go:216:6 ctrl_2__go_keep")
	return n
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:220:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__go_keep
	r := f(x)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:230:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_keep(n string) string {rt.P("fixture.go:237:6 ctrl_2__chan_keep")
	return n
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:241:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__chan_keep
	r := f(x)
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

func ctrl_2__wg_keep(n string) string {rt.P("fixture.go:261:6 ctrl_2__wg_keep")
	return n
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:265:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__wg_keep
	r := f(x)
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
	"flow_value_call__go": flow_value_call__go,
	"flow_value_call__chan": flow_value_call__chan,
	"flow_value_call__wg": flow_value_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_value_call_string__go": flow_value_call_string__go,
	"flow_value_call_string__chan": flow_value_call_string__chan,
	"flow_value_call_string__wg": flow_value_call_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
