package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_shadow_inner__go_in struct{ v int }

type flow_shadow_inner__go_out struct {
	flow_shadow_inner__go_in
	v int
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:22:6 ctxGoE")
	o := flow_shadow_inner__go_out{flow_shadow_inner__go_in: flow_shadow_inner__go_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__go_in.v
	}
	sink(r)
	close(ctxDone)
}

func flow_shadow_inner__go() {rt.P("fixture.go:34:6 flow_shadow_inner__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flow_shadow_inner__chan_in struct{ v int }

type flow_shadow_inner__chan_out struct {
	flow_shadow_inner__chan_in
	v int
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:48:6 ctxChanE")
	ctxSrc := <-ctxCh
	o := flow_shadow_inner__chan_out{flow_shadow_inner__chan_in: flow_shadow_inner__chan_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__chan_in.v
	}
	sink(r)
	close(ctxDone)
}

func flow_shadow_inner__chan() {rt.P("fixture.go:61:6 flow_shadow_inner__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_shadow_inner__wg_in struct{ v int }

type flow_shadow_inner__wg_out struct {
	flow_shadow_inner__wg_in
	v int
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:77:6 ctxWgE")
	o := flow_shadow_inner__wg_out{flow_shadow_inner__wg_in: flow_shadow_inner__wg_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__wg_in.v
	}
	sink(r)
	ctxGroup.Done()
}

func flow_shadow_inner__wg() {rt.P("fixture.go:89:6 flow_shadow_inner__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_in struct{ v int }

type ctrl_1__go_out struct {
	ctrl_1__go_in
	v int
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:104:6 ctxGoC")
	o := ctrl_1__go_out{ctrl_1__go_in: ctrl_1__go_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__go_in.v
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:116:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_in struct{ v int }

type ctrl_1__chan_out struct {
	ctrl_1__chan_in
	v int
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:130:6 ctxChanC")
	ctxSrc := <-ctxCh
	o := ctrl_1__chan_out{ctrl_1__chan_in: ctrl_1__chan_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__chan_in.v
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:143:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_in struct{ v int }

type ctrl_1__wg_out struct {
	ctrl_1__wg_in
	v int
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:159:6 ctxWgC")
	o := ctrl_1__wg_out{ctrl_1__wg_in: ctrl_1__wg_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__wg_in.v
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:171:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_shadow_inner_string__go_in struct{ v string }

type flow_shadow_inner_string__go_out struct {
	flow_shadow_inner_string__go_in
	v string
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:186:6 ctxGoSE")
	o := flow_shadow_inner_string__go_out{flow_shadow_inner_string__go_in: flow_shadow_inner_string__go_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__go_in.v
	}
	sinkString(r)
	close(ctxDone)
}

func flow_shadow_inner_string__go() {rt.P("fixture.go:198:6 flow_shadow_inner_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_shadow_inner_string__chan_in struct{ v string }

type flow_shadow_inner_string__chan_out struct {
	flow_shadow_inner_string__chan_in
	v string
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:212:6 ctxChanSE")
	ctxSrc := <-ctxCh
	o := flow_shadow_inner_string__chan_out{flow_shadow_inner_string__chan_in: flow_shadow_inner_string__chan_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__chan_in.v
	}
	sinkString(r)
	close(ctxDone)
}

func flow_shadow_inner_string__chan() {rt.P("fixture.go:225:6 flow_shadow_inner_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_shadow_inner_string__wg_in struct{ v string }

type flow_shadow_inner_string__wg_out struct {
	flow_shadow_inner_string__wg_in
	v string
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:241:6 ctxWgSE")
	o := flow_shadow_inner_string__wg_out{flow_shadow_inner_string__wg_in: flow_shadow_inner_string__wg_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__wg_in.v
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_shadow_inner_string__wg() {rt.P("fixture.go:253:6 flow_shadow_inner_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_in struct{ v string }

type ctrl_2__go_out struct {
	ctrl_2__go_in
	v string
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:268:6 ctxGoSC")
	o := ctrl_2__go_out{ctrl_2__go_in: ctrl_2__go_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__go_in.v
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:280:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_in struct{ v string }

type ctrl_2__chan_out struct {
	ctrl_2__chan_in
	v string
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:294:6 ctxChanSC")
	ctxSrc := <-ctxCh
	o := ctrl_2__chan_out{ctrl_2__chan_in: ctrl_2__chan_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__chan_in.v
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:307:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_in struct{ v string }

type ctrl_2__wg_out struct {
	ctrl_2__wg_in
	v string
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:323:6 ctxWgSC")
	o := ctrl_2__wg_out{ctrl_2__wg_in: ctrl_2__wg_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__wg_in.v
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:335:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_shadow_inner__go": flow_shadow_inner__go,
	"flow_shadow_inner__chan": flow_shadow_inner__chan,
	"flow_shadow_inner__wg": flow_shadow_inner__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_shadow_inner_string__go": flow_shadow_inner_string__go,
	"flow_shadow_inner_string__chan": flow_shadow_inner_string__chan,
	"flow_shadow_inner_string__wg": flow_shadow_inner_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
