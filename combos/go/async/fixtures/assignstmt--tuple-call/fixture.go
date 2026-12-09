package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tuple_second__go_pair(p, q int) (int, int) {rt.P("fixture.go:15:6 flow_tuple_second__go_pair")
	return q, p
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:19:6 ctxGoE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__go_pair(p, q)
	_ = b
	sink(a)
	close(ctxDone)
}

func flow_tuple_second__go() {rt.P("fixture.go:30:6 flow_tuple_second__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_tuple_second__chan_pair(p, q int) (int, int) {rt.P("fixture.go:37:6 flow_tuple_second__chan_pair")
	return q, p
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:41:6 ctxChanE")
	ctxSrc := <-ctxCh
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__chan_pair(p, q)
	_ = b
	sink(a)
	close(ctxDone)
}

func flow_tuple_second__chan() {rt.P("fixture.go:53:6 flow_tuple_second__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_tuple_second__wg_pair(p, q int) (int, int) {rt.P("fixture.go:62:6 flow_tuple_second__wg_pair")
	return q, p
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:66:6 ctxWgE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__wg_pair(p, q)
	_ = b
	sink(a)
	ctxGroup.Done()
}

func flow_tuple_second__wg() {rt.P("fixture.go:77:6 flow_tuple_second__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_pair(p, q int) (int, int) {rt.P("fixture.go:85:6 ctrl_1__go_pair")
	return q, p
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:89:6 ctxGoC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__go_pair(p, q)
	_ = b
	sink(a)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:100:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_pair(p, q int) (int, int) {rt.P("fixture.go:107:6 ctrl_1__chan_pair")
	return q, p
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:111:6 ctxChanC")
	ctxSrc := <-ctxCh
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__chan_pair(p, q)
	_ = b
	sink(a)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:123:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_pair(p, q int) (int, int) {rt.P("fixture.go:132:6 ctrl_1__wg_pair")
	return q, p
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:136:6 ctxWgC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__wg_pair(p, q)
	_ = b
	sink(a)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:147:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_tuple_second_string__go_pair(p, q string) (string, string) {rt.P("fixture.go:155:6 flow_tuple_second_string__go_pair")
	return q, p
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:159:6 ctxGoSE")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__go_pair(p, q)
	_ = b
	sinkString(a)
	close(ctxDone)
}

func flow_tuple_second_string__go() {rt.P("fixture.go:170:6 flow_tuple_second_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_tuple_second_string__chan_pair(p, q string) (string, string) {rt.P("fixture.go:177:6 flow_tuple_second_string__chan_pair")
	return q, p
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:181:6 ctxChanSE")
	ctxSrc := <-ctxCh
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__chan_pair(p, q)
	_ = b
	sinkString(a)
	close(ctxDone)
}

func flow_tuple_second_string__chan() {rt.P("fixture.go:193:6 flow_tuple_second_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_tuple_second_string__wg_pair(p, q string) (string, string) {rt.P("fixture.go:202:6 flow_tuple_second_string__wg_pair")
	return q, p
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:206:6 ctxWgSE")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__wg_pair(p, q)
	_ = b
	sinkString(a)
	ctxGroup.Done()
}

func flow_tuple_second_string__wg() {rt.P("fixture.go:217:6 flow_tuple_second_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_pair(p, q string) (string, string) {rt.P("fixture.go:225:6 ctrl_2__go_pair")
	return q, p
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:229:6 ctxGoSC")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__go_pair(p, q)
	_ = b
	sinkString(a)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:240:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_pair(p, q string) (string, string) {rt.P("fixture.go:247:6 ctrl_2__chan_pair")
	return q, p
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:251:6 ctxChanSC")
	ctxSrc := <-ctxCh
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__chan_pair(p, q)
	_ = b
	sinkString(a)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:263:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_pair(p, q string) (string, string) {rt.P("fixture.go:272:6 ctrl_2__wg_pair")
	return q, p
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:276:6 ctxWgSC")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__wg_pair(p, q)
	_ = b
	sinkString(a)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:287:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_tuple_second__go": flow_tuple_second__go,
	"flow_tuple_second__chan": flow_tuple_second__chan,
	"flow_tuple_second__wg": flow_tuple_second__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_tuple_second_string__go": flow_tuple_second_string__go,
	"flow_tuple_second_string__chan": flow_tuple_second_string__chan,
	"flow_tuple_second_string__wg": flow_tuple_second_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
