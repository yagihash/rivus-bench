package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum_flow_defined_receiver__go int

func (n flowNum_flow_defined_receiver__go) val() int {rt.P("fixture.go:17:44 flowNum_flow_defined_receiver__go.val")
	return int(n)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:21:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__go(x)
	r := n.val()
	sink(r)
	close(ctxDone)
}

func flow_defined_receiver__go() {rt.P("fixture.go:31:6 flow_defined_receiver__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowNum_flow_defined_receiver__chan int

func (n flowNum_flow_defined_receiver__chan) val() int {rt.P("fixture.go:40:46 flowNum_flow_defined_receiver__chan.val")
	return int(n)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:44:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__chan(x)
	r := n.val()
	sink(r)
	close(ctxDone)
}

func flow_defined_receiver__chan() {rt.P("fixture.go:55:6 flow_defined_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowNum_flow_defined_receiver__wg int

func (n flowNum_flow_defined_receiver__wg) val() int {rt.P("fixture.go:66:44 flowNum_flow_defined_receiver__wg.val")
	return int(n)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:70:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__wg(x)
	r := n.val()
	sink(r)
	ctxGroup.Done()
}

func flow_defined_receiver__wg() {rt.P("fixture.go:80:6 flow_defined_receiver__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowNum_ctrl_1__go int

func (n flowNum_ctrl_1__go) val() int {rt.P("fixture.go:90:29 flowNum_ctrl_1__go.val")
	return int(n)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:94:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__go(x)
	r := n.val()
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:104:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowNum_ctrl_1__chan int

func (n flowNum_ctrl_1__chan) val() int {rt.P("fixture.go:113:31 flowNum_ctrl_1__chan.val")
	return int(n)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:117:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__chan(x)
	r := n.val()
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:128:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowNum_ctrl_1__wg int

func (n flowNum_ctrl_1__wg) val() int {rt.P("fixture.go:139:29 flowNum_ctrl_1__wg.val")
	return int(n)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:143:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__wg(x)
	r := n.val()
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:153:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowNum_flow_defined_receiver_string__go string

func (n flowNum_flow_defined_receiver_string__go) val() string {rt.P("fixture.go:163:51 flowNum_flow_defined_receiver_string__go.val")
	return string(n)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:167:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__go(x)
	r := n.val()
	sinkString(r)
	close(ctxDone)
}

func flow_defined_receiver_string__go() {rt.P("fixture.go:177:6 flow_defined_receiver_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowNum_flow_defined_receiver_string__chan string

func (n flowNum_flow_defined_receiver_string__chan) val() string {rt.P("fixture.go:186:53 flowNum_flow_defined_receiver_string__chan.val")
	return string(n)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:190:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__chan(x)
	r := n.val()
	sinkString(r)
	close(ctxDone)
}

func flow_defined_receiver_string__chan() {rt.P("fixture.go:201:6 flow_defined_receiver_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowNum_flow_defined_receiver_string__wg string

func (n flowNum_flow_defined_receiver_string__wg) val() string {rt.P("fixture.go:212:51 flowNum_flow_defined_receiver_string__wg.val")
	return string(n)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:216:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__wg(x)
	r := n.val()
	sinkString(r)
	ctxGroup.Done()
}

func flow_defined_receiver_string__wg() {rt.P("fixture.go:226:6 flow_defined_receiver_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowNum_ctrl_2__go string

func (n flowNum_ctrl_2__go) val() string {rt.P("fixture.go:236:29 flowNum_ctrl_2__go.val")
	return string(n)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:240:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__go(x)
	r := n.val()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:250:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowNum_ctrl_2__chan string

func (n flowNum_ctrl_2__chan) val() string {rt.P("fixture.go:259:31 flowNum_ctrl_2__chan.val")
	return string(n)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:263:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__chan(x)
	r := n.val()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:274:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowNum_ctrl_2__wg string

func (n flowNum_ctrl_2__wg) val() string {rt.P("fixture.go:285:29 flowNum_ctrl_2__wg.val")
	return string(n)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:289:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__wg(x)
	r := n.val()
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:299:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_defined_receiver__go": flow_defined_receiver__go,
	"flow_defined_receiver__chan": flow_defined_receiver__chan,
	"flow_defined_receiver__wg": flow_defined_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_defined_receiver_string__go": flow_defined_receiver_string__go,
	"flow_defined_receiver_string__chan": flow_defined_receiver_string__chan,
	"flow_defined_receiver_string__wg": flow_defined_receiver_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
