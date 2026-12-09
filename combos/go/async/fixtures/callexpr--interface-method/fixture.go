package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__go interface{ add(n int) int }

type flowImplflow_iface_receiver__go struct{ base int }

func (a flowImplflow_iface_receiver__go) add(n int) int {rt.P("fixture.go:19:42 flowImplflow_iface_receiver__go.add")
	return a.base + n
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:23:6 ctxGoE")
	var s flowAdderflow_iface_receiver__go = flowImplflow_iface_receiver__go{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
	close(ctxDone)
}

func flow_iface_receiver__go() {rt.P("fixture.go:33:6 flow_iface_receiver__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowAdderflow_iface_receiver__chan interface{ add(n int) int }

type flowImplflow_iface_receiver__chan struct{ base int }

func (a flowImplflow_iface_receiver__chan) add(n int) int {rt.P("fixture.go:44:44 flowImplflow_iface_receiver__chan.add")
	return a.base + n
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:48:6 ctxChanE")
	ctxSrc := <-ctxCh
	var s flowAdderflow_iface_receiver__chan = flowImplflow_iface_receiver__chan{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
	close(ctxDone)
}

func flow_iface_receiver__chan() {rt.P("fixture.go:59:6 flow_iface_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAdderflow_iface_receiver__wg interface{ add(n int) int }

type flowImplflow_iface_receiver__wg struct{ base int }

func (a flowImplflow_iface_receiver__wg) add(n int) int {rt.P("fixture.go:72:42 flowImplflow_iface_receiver__wg.add")
	return a.base + n
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:76:6 ctxWgE")
	var s flowAdderflow_iface_receiver__wg = flowImplflow_iface_receiver__wg{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
	ctxGroup.Done()
}

func flow_iface_receiver__wg() {rt.P("fixture.go:86:6 flow_iface_receiver__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowAdderctrl_1__go interface{ add(n int) int }

type flowImplctrl_1__go struct{ base int }

func (a flowImplctrl_1__go) add(n int) int {rt.P("fixture.go:98:29 flowImplctrl_1__go.add")
	return a.base + n
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:102:6 ctxGoC")
	var s flowAdderctrl_1__go = flowImplctrl_1__go{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:112:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowAdderctrl_1__chan interface{ add(n int) int }

type flowImplctrl_1__chan struct{ base int }

func (a flowImplctrl_1__chan) add(n int) int {rt.P("fixture.go:123:31 flowImplctrl_1__chan.add")
	return a.base + n
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:127:6 ctxChanC")
	ctxSrc := <-ctxCh
	var s flowAdderctrl_1__chan = flowImplctrl_1__chan{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:138:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAdderctrl_1__wg interface{ add(n int) int }

type flowImplctrl_1__wg struct{ base int }

func (a flowImplctrl_1__wg) add(n int) int {rt.P("fixture.go:151:29 flowImplctrl_1__wg.add")
	return a.base + n
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:155:6 ctxWgC")
	var s flowAdderctrl_1__wg = flowImplctrl_1__wg{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:165:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowAdderflow_iface_receiver_string__go interface{ add(n string) string }

type flowImplflow_iface_receiver_string__go struct{ base string }

func (a flowImplflow_iface_receiver_string__go) add(n string) string {rt.P("fixture.go:177:49 flowImplflow_iface_receiver_string__go.add")
	return a.base + n
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:181:6 ctxGoSE")
	var s flowAdderflow_iface_receiver_string__go = flowImplflow_iface_receiver_string__go{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
	close(ctxDone)
}

func flow_iface_receiver_string__go() {rt.P("fixture.go:191:6 flow_iface_receiver_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowAdderflow_iface_receiver_string__chan interface{ add(n string) string }

type flowImplflow_iface_receiver_string__chan struct{ base string }

func (a flowImplflow_iface_receiver_string__chan) add(n string) string {rt.P("fixture.go:202:51 flowImplflow_iface_receiver_string__chan.add")
	return a.base + n
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:206:6 ctxChanSE")
	ctxSrc := <-ctxCh
	var s flowAdderflow_iface_receiver_string__chan = flowImplflow_iface_receiver_string__chan{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
	close(ctxDone)
}

func flow_iface_receiver_string__chan() {rt.P("fixture.go:217:6 flow_iface_receiver_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAdderflow_iface_receiver_string__wg interface{ add(n string) string }

type flowImplflow_iface_receiver_string__wg struct{ base string }

func (a flowImplflow_iface_receiver_string__wg) add(n string) string {rt.P("fixture.go:230:49 flowImplflow_iface_receiver_string__wg.add")
	return a.base + n
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:234:6 ctxWgSE")
	var s flowAdderflow_iface_receiver_string__wg = flowImplflow_iface_receiver_string__wg{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
	ctxGroup.Done()
}

func flow_iface_receiver_string__wg() {rt.P("fixture.go:244:6 flow_iface_receiver_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowAdderctrl_2__go interface{ add(n string) string }

type flowImplctrl_2__go struct{ base string }

func (a flowImplctrl_2__go) add(n string) string {rt.P("fixture.go:256:29 flowImplctrl_2__go.add")
	return a.base + n
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:260:6 ctxGoSC")
	var s flowAdderctrl_2__go = flowImplctrl_2__go{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:270:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowAdderctrl_2__chan interface{ add(n string) string }

type flowImplctrl_2__chan struct{ base string }

func (a flowImplctrl_2__chan) add(n string) string {rt.P("fixture.go:281:31 flowImplctrl_2__chan.add")
	return a.base + n
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:285:6 ctxChanSC")
	ctxSrc := <-ctxCh
	var s flowAdderctrl_2__chan = flowImplctrl_2__chan{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:296:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAdderctrl_2__wg interface{ add(n string) string }

type flowImplctrl_2__wg struct{ base string }

func (a flowImplctrl_2__wg) add(n string) string {rt.P("fixture.go:309:29 flowImplctrl_2__wg.add")
	return a.base + n
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:313:6 ctxWgSC")
	var s flowAdderctrl_2__wg = flowImplctrl_2__wg{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:323:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_iface_receiver__go": flow_iface_receiver__go,
	"flow_iface_receiver__chan": flow_iface_receiver__chan,
	"flow_iface_receiver__wg": flow_iface_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_iface_receiver_string__go": flow_iface_receiver_string__go,
	"flow_iface_receiver_string__chan": flow_iface_receiver_string__chan,
	"flow_iface_receiver_string__wg": flow_iface_receiver_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
