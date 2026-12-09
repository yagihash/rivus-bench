package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first__go_get interface{ get() int }

type flow_dynamic_first__go_x struct{ n int }

func (x flow_dynamic_first__go_x) get() int {rt.P("fixture.go:19:35 flow_dynamic_first__go_x.get")
	return x.n
}

type flow_dynamic_first__go_y struct{ n int }

func (y flow_dynamic_first__go_y) get() int {rt.P("fixture.go:25:35 flow_dynamic_first__go_y.get")
	return y.n + -5
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:29:6 ctxGoE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__go_get = flow_dynamic_first__go_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__go_y{n: y}
	}
	r := i.get()
	sink(r)
	close(ctxDone)
}

func flow_dynamic_first__go() {rt.P("fixture.go:43:6 flow_dynamic_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flow_dynamic_first__chan_get interface{ get() int }

type flow_dynamic_first__chan_x struct{ n int }

func (x flow_dynamic_first__chan_x) get() int {rt.P("fixture.go:54:37 flow_dynamic_first__chan_x.get")
	return x.n
}

type flow_dynamic_first__chan_y struct{ n int }

func (y flow_dynamic_first__chan_y) get() int {rt.P("fixture.go:60:37 flow_dynamic_first__chan_y.get")
	return y.n + -5
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:64:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__chan_get = flow_dynamic_first__chan_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__chan_y{n: y}
	}
	r := i.get()
	sink(r)
	close(ctxDone)
}

func flow_dynamic_first__chan() {rt.P("fixture.go:79:6 flow_dynamic_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_dynamic_first__wg_get interface{ get() int }

type flow_dynamic_first__wg_x struct{ n int }

func (x flow_dynamic_first__wg_x) get() int {rt.P("fixture.go:92:35 flow_dynamic_first__wg_x.get")
	return x.n
}

type flow_dynamic_first__wg_y struct{ n int }

func (y flow_dynamic_first__wg_y) get() int {rt.P("fixture.go:98:35 flow_dynamic_first__wg_y.get")
	return y.n + -5
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:102:6 ctxWgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__wg_get = flow_dynamic_first__wg_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__wg_y{n: y}
	}
	r := i.get()
	sink(r)
	ctxGroup.Done()
}

func flow_dynamic_first__wg() {rt.P("fixture.go:116:6 flow_dynamic_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_get interface{ get() int }

type ctrl_1__go_x struct{ n int }

func (x ctrl_1__go_x) get() int {rt.P("fixture.go:128:23 ctrl_1__go_x.get")
	return x.n
}

type ctrl_1__go_y struct{ n int }

func (y ctrl_1__go_y) get() int {rt.P("fixture.go:134:23 ctrl_1__go_y.get")
	return y.n + -5
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:138:6 ctxGoC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__go_get = ctrl_1__go_x{n: x}
	if rt.D() {
		i = ctrl_1__go_y{n: y}
	}
	r := i.get()
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:152:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_get interface{ get() int }

type ctrl_1__chan_x struct{ n int }

func (x ctrl_1__chan_x) get() int {rt.P("fixture.go:163:25 ctrl_1__chan_x.get")
	return x.n
}

type ctrl_1__chan_y struct{ n int }

func (y ctrl_1__chan_y) get() int {rt.P("fixture.go:169:25 ctrl_1__chan_y.get")
	return y.n + -5
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:173:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__chan_get = ctrl_1__chan_x{n: x}
	if rt.D() {
		i = ctrl_1__chan_y{n: y}
	}
	r := i.get()
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:188:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_get interface{ get() int }

type ctrl_1__wg_x struct{ n int }

func (x ctrl_1__wg_x) get() int {rt.P("fixture.go:201:23 ctrl_1__wg_x.get")
	return x.n
}

type ctrl_1__wg_y struct{ n int }

func (y ctrl_1__wg_y) get() int {rt.P("fixture.go:207:23 ctrl_1__wg_y.get")
	return y.n + -5
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:211:6 ctxWgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__wg_get = ctrl_1__wg_x{n: x}
	if rt.D() {
		i = ctrl_1__wg_y{n: y}
	}
	r := i.get()
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:225:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_dynamic_first_string__go_get interface{ get() string }

type flow_dynamic_first_string__go_x struct{ n string }

func (x flow_dynamic_first_string__go_x) get() string {rt.P("fixture.go:237:42 flow_dynamic_first_string__go_x.get")
	return x.n
}

type flow_dynamic_first_string__go_y struct{ n string }

func (y flow_dynamic_first_string__go_y) get() string {rt.P("fixture.go:243:42 flow_dynamic_first_string__go_y.get")
	return y.n + "mark"
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:247:6 ctxGoSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__go_get = flow_dynamic_first_string__go_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__go_y{n: y}
	}
	r := i.get()
	sinkString(r)
	close(ctxDone)
}

func flow_dynamic_first_string__go() {rt.P("fixture.go:261:6 flow_dynamic_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_dynamic_first_string__chan_get interface{ get() string }

type flow_dynamic_first_string__chan_x struct{ n string }

func (x flow_dynamic_first_string__chan_x) get() string {rt.P("fixture.go:272:44 flow_dynamic_first_string__chan_x.get")
	return x.n
}

type flow_dynamic_first_string__chan_y struct{ n string }

func (y flow_dynamic_first_string__chan_y) get() string {rt.P("fixture.go:278:44 flow_dynamic_first_string__chan_y.get")
	return y.n + "mark"
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:282:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__chan_get = flow_dynamic_first_string__chan_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__chan_y{n: y}
	}
	r := i.get()
	sinkString(r)
	close(ctxDone)
}

func flow_dynamic_first_string__chan() {rt.P("fixture.go:297:6 flow_dynamic_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_dynamic_first_string__wg_get interface{ get() string }

type flow_dynamic_first_string__wg_x struct{ n string }

func (x flow_dynamic_first_string__wg_x) get() string {rt.P("fixture.go:310:42 flow_dynamic_first_string__wg_x.get")
	return x.n
}

type flow_dynamic_first_string__wg_y struct{ n string }

func (y flow_dynamic_first_string__wg_y) get() string {rt.P("fixture.go:316:42 flow_dynamic_first_string__wg_y.get")
	return y.n + "mark"
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:320:6 ctxWgSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__wg_get = flow_dynamic_first_string__wg_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__wg_y{n: y}
	}
	r := i.get()
	sinkString(r)
	ctxGroup.Done()
}

func flow_dynamic_first_string__wg() {rt.P("fixture.go:334:6 flow_dynamic_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_get interface{ get() string }

type ctrl_2__go_x struct{ n string }

func (x ctrl_2__go_x) get() string {rt.P("fixture.go:346:23 ctrl_2__go_x.get")
	return x.n
}

type ctrl_2__go_y struct{ n string }

func (y ctrl_2__go_y) get() string {rt.P("fixture.go:352:23 ctrl_2__go_y.get")
	return y.n + "mark"
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:356:6 ctxGoSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__go_get = ctrl_2__go_x{n: x}
	if rt.D() {
		i = ctrl_2__go_y{n: y}
	}
	r := i.get()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:370:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_get interface{ get() string }

type ctrl_2__chan_x struct{ n string }

func (x ctrl_2__chan_x) get() string {rt.P("fixture.go:381:25 ctrl_2__chan_x.get")
	return x.n
}

type ctrl_2__chan_y struct{ n string }

func (y ctrl_2__chan_y) get() string {rt.P("fixture.go:387:25 ctrl_2__chan_y.get")
	return y.n + "mark"
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:391:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__chan_get = ctrl_2__chan_x{n: x}
	if rt.D() {
		i = ctrl_2__chan_y{n: y}
	}
	r := i.get()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:406:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_get interface{ get() string }

type ctrl_2__wg_x struct{ n string }

func (x ctrl_2__wg_x) get() string {rt.P("fixture.go:419:23 ctrl_2__wg_x.get")
	return x.n
}

type ctrl_2__wg_y struct{ n string }

func (y ctrl_2__wg_y) get() string {rt.P("fixture.go:425:23 ctrl_2__wg_y.get")
	return y.n + "mark"
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:429:6 ctxWgSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__wg_get = ctrl_2__wg_x{n: x}
	if rt.D() {
		i = ctrl_2__wg_y{n: y}
	}
	r := i.get()
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:443:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_dynamic_first__go": flow_dynamic_first__go,
	"flow_dynamic_first__chan": flow_dynamic_first__chan,
	"flow_dynamic_first__wg": flow_dynamic_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_dynamic_first_string__go": flow_dynamic_first_string__go,
	"flow_dynamic_first_string__chan": flow_dynamic_first_string__chan,
	"flow_dynamic_first_string__wg": flow_dynamic_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
