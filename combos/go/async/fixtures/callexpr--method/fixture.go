package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAccflow_method_receiver__go struct{ base int }

func (a flowAccflow_method_receiver__go) add(n int) int {rt.P("fixture.go:17:42 flowAccflow_method_receiver__go.add")
	return a.base + n
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:21:6 ctxGoE")
	acc := flowAccflow_method_receiver__go{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
	close(ctxDone)
}

func flow_method_receiver__go() {rt.P("fixture.go:31:6 flow_method_receiver__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowAccflow_method_receiver__chan struct{ base int }

func (a flowAccflow_method_receiver__chan) add(n int) int {rt.P("fixture.go:40:44 flowAccflow_method_receiver__chan.add")
	return a.base + n
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:44:6 ctxChanE")
	ctxSrc := <-ctxCh
	acc := flowAccflow_method_receiver__chan{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
	close(ctxDone)
}

func flow_method_receiver__chan() {rt.P("fixture.go:55:6 flow_method_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAccflow_method_receiver__wg struct{ base int }

func (a flowAccflow_method_receiver__wg) add(n int) int {rt.P("fixture.go:66:42 flowAccflow_method_receiver__wg.add")
	return a.base + n
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:70:6 ctxWgE")
	acc := flowAccflow_method_receiver__wg{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
	ctxGroup.Done()
}

func flow_method_receiver__wg() {rt.P("fixture.go:80:6 flow_method_receiver__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowAccctrl_1__go struct{ base int }

func (a flowAccctrl_1__go) add(n int) int {rt.P("fixture.go:90:28 flowAccctrl_1__go.add")
	return a.base + n
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:94:6 ctxGoC")
	acc := flowAccctrl_1__go{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:104:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowAccctrl_1__chan struct{ base int }

func (a flowAccctrl_1__chan) add(n int) int {rt.P("fixture.go:113:30 flowAccctrl_1__chan.add")
	return a.base + n
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:117:6 ctxChanC")
	ctxSrc := <-ctxCh
	acc := flowAccctrl_1__chan{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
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

type flowAccctrl_1__wg struct{ base int }

func (a flowAccctrl_1__wg) add(n int) int {rt.P("fixture.go:139:28 flowAccctrl_1__wg.add")
	return a.base + n
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:143:6 ctxWgC")
	acc := flowAccctrl_1__wg{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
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

type flowAccflow_method_receiver_string__go struct{ base string }

func (a flowAccflow_method_receiver_string__go) add(n string) string {rt.P("fixture.go:163:49 flowAccflow_method_receiver_string__go.add")
	return a.base + n
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:167:6 ctxGoSE")
	acc := flowAccflow_method_receiver_string__go{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
	close(ctxDone)
}

func flow_method_receiver_string__go() {rt.P("fixture.go:177:6 flow_method_receiver_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowAccflow_method_receiver_string__chan struct{ base string }

func (a flowAccflow_method_receiver_string__chan) add(n string) string {rt.P("fixture.go:186:51 flowAccflow_method_receiver_string__chan.add")
	return a.base + n
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:190:6 ctxChanSE")
	ctxSrc := <-ctxCh
	acc := flowAccflow_method_receiver_string__chan{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
	close(ctxDone)
}

func flow_method_receiver_string__chan() {rt.P("fixture.go:201:6 flow_method_receiver_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAccflow_method_receiver_string__wg struct{ base string }

func (a flowAccflow_method_receiver_string__wg) add(n string) string {rt.P("fixture.go:212:49 flowAccflow_method_receiver_string__wg.add")
	return a.base + n
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:216:6 ctxWgSE")
	acc := flowAccflow_method_receiver_string__wg{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
	ctxGroup.Done()
}

func flow_method_receiver_string__wg() {rt.P("fixture.go:226:6 flow_method_receiver_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowAccctrl_2__go struct{ base string }

func (a flowAccctrl_2__go) add(n string) string {rt.P("fixture.go:236:28 flowAccctrl_2__go.add")
	return a.base + n
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:240:6 ctxGoSC")
	acc := flowAccctrl_2__go{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:250:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowAccctrl_2__chan struct{ base string }

func (a flowAccctrl_2__chan) add(n string) string {rt.P("fixture.go:259:30 flowAccctrl_2__chan.add")
	return a.base + n
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:263:6 ctxChanSC")
	ctxSrc := <-ctxCh
	acc := flowAccctrl_2__chan{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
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

type flowAccctrl_2__wg struct{ base string }

func (a flowAccctrl_2__wg) add(n string) string {rt.P("fixture.go:285:28 flowAccctrl_2__wg.add")
	return a.base + n
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:289:6 ctxWgSC")
	acc := flowAccctrl_2__wg{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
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
	"flow_method_receiver__go": flow_method_receiver__go,
	"flow_method_receiver__chan": flow_method_receiver__chan,
	"flow_method_receiver__wg": flow_method_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_method_receiver_string__go": flow_method_receiver_string__go,
	"flow_method_receiver_string__chan": flow_method_receiver_string__chan,
	"flow_method_receiver_string__wg": flow_method_receiver_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
