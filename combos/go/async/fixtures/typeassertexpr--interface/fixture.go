package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__go interface{ get() int }

type flowG_flow_assert_interface__go struct{ n int }

func (g flowG_flow_assert_interface__go) get() int {rt.P("fixture.go:19:42 flowG_flow_assert_interface__go.get")
	return g.n
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:23:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__go{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__go)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	close(ctxDone)
}

func flow_assert_interface__go() {rt.P("fixture.go:37:6 flow_assert_interface__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowGetter_flow_assert_interface__chan interface{ get() int }

type flowG_flow_assert_interface__chan struct{ n int }

func (g flowG_flow_assert_interface__chan) get() int {rt.P("fixture.go:48:44 flowG_flow_assert_interface__chan.get")
	return g.n
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:52:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__chan{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__chan)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	close(ctxDone)
}

func flow_assert_interface__chan() {rt.P("fixture.go:67:6 flow_assert_interface__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowGetter_flow_assert_interface__wg interface{ get() int }

type flowG_flow_assert_interface__wg struct{ n int }

func (g flowG_flow_assert_interface__wg) get() int {rt.P("fixture.go:80:42 flowG_flow_assert_interface__wg.get")
	return g.n
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:84:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__wg{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__wg)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	ctxGroup.Done()
}

func flow_assert_interface__wg() {rt.P("fixture.go:98:6 flow_assert_interface__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowGetter_ctrl_1__go interface{ get() int }

type flowG_ctrl_1__go struct{ n int }

func (g flowG_ctrl_1__go) get() int {rt.P("fixture.go:110:27 flowG_ctrl_1__go.get")
	return g.n
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:114:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__go{n: x}
	s, ok := i.(flowGetter_ctrl_1__go)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:128:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowGetter_ctrl_1__chan interface{ get() int }

type flowG_ctrl_1__chan struct{ n int }

func (g flowG_ctrl_1__chan) get() int {rt.P("fixture.go:139:29 flowG_ctrl_1__chan.get")
	return g.n
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:143:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__chan{n: x}
	s, ok := i.(flowGetter_ctrl_1__chan)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:158:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowGetter_ctrl_1__wg interface{ get() int }

type flowG_ctrl_1__wg struct{ n int }

func (g flowG_ctrl_1__wg) get() int {rt.P("fixture.go:171:27 flowG_ctrl_1__wg.get")
	return g.n
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:175:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__wg{n: x}
	s, ok := i.(flowGetter_ctrl_1__wg)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:189:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowGetter_flow_assert_interface_string__go interface{ get() string }

type flowG_flow_assert_interface_string__go struct{ n string }

func (g flowG_flow_assert_interface_string__go) get() string {rt.P("fixture.go:201:49 flowG_flow_assert_interface_string__go.get")
	return g.n
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:205:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__go{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__go)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	close(ctxDone)
}

func flow_assert_interface_string__go() {rt.P("fixture.go:219:6 flow_assert_interface_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowGetter_flow_assert_interface_string__chan interface{ get() string }

type flowG_flow_assert_interface_string__chan struct{ n string }

func (g flowG_flow_assert_interface_string__chan) get() string {rt.P("fixture.go:230:51 flowG_flow_assert_interface_string__chan.get")
	return g.n
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:234:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__chan{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__chan)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	close(ctxDone)
}

func flow_assert_interface_string__chan() {rt.P("fixture.go:249:6 flow_assert_interface_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowGetter_flow_assert_interface_string__wg interface{ get() string }

type flowG_flow_assert_interface_string__wg struct{ n string }

func (g flowG_flow_assert_interface_string__wg) get() string {rt.P("fixture.go:262:49 flowG_flow_assert_interface_string__wg.get")
	return g.n
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:266:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__wg{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__wg)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_assert_interface_string__wg() {rt.P("fixture.go:280:6 flow_assert_interface_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowGetter_ctrl_2__go interface{ get() string }

type flowG_ctrl_2__go struct{ n string }

func (g flowG_ctrl_2__go) get() string {rt.P("fixture.go:292:27 flowG_ctrl_2__go.get")
	return g.n
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:296:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__go{n: x}
	s, ok := i.(flowGetter_ctrl_2__go)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:310:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowGetter_ctrl_2__chan interface{ get() string }

type flowG_ctrl_2__chan struct{ n string }

func (g flowG_ctrl_2__chan) get() string {rt.P("fixture.go:321:29 flowG_ctrl_2__chan.get")
	return g.n
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:325:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__chan{n: x}
	s, ok := i.(flowGetter_ctrl_2__chan)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:340:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowGetter_ctrl_2__wg interface{ get() string }

type flowG_ctrl_2__wg struct{ n string }

func (g flowG_ctrl_2__wg) get() string {rt.P("fixture.go:353:27 flowG_ctrl_2__wg.get")
	return g.n
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:357:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__wg{n: x}
	s, ok := i.(flowGetter_ctrl_2__wg)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:371:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_assert_interface__go": flow_assert_interface__go,
	"flow_assert_interface__chan": flow_assert_interface__chan,
	"flow_assert_interface__wg": flow_assert_interface__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_assert_interface_string__go": flow_assert_interface_string__go,
	"flow_assert_interface_string__chan": flow_assert_interface_string__chan,
	"flow_assert_interface_string__wg": flow_assert_interface_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
