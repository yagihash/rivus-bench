package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowInner_flow_promoted_keep__go struct{ v int }

func (i *flowInner_flow_promoted_keep__go) put(n int) {rt.P("fixture.go:17:44 flowInner_flow_promoted_keep__go.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__go struct {
	flowInner_flow_promoted_keep__go
	w int
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:26:6 ctxGoE")
	o := flowOuter_flow_promoted_keep__go{flowInner_flow_promoted_keep__go: flowInner_flow_promoted_keep__go{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func flow_promoted_keep__go() {rt.P("fixture.go:42:6 flow_promoted_keep__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowInner_flow_promoted_keep__chan struct{ v int }

func (i *flowInner_flow_promoted_keep__chan) put(n int) {rt.P("fixture.go:51:46 flowInner_flow_promoted_keep__chan.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__chan struct {
	flowInner_flow_promoted_keep__chan
	w int
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:60:6 ctxChanE")
	ctxSrc := <-ctxCh
	o := flowOuter_flow_promoted_keep__chan{flowInner_flow_promoted_keep__chan: flowInner_flow_promoted_keep__chan{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func flow_promoted_keep__chan() {rt.P("fixture.go:77:6 flow_promoted_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowInner_flow_promoted_keep__wg struct{ v int }

func (i *flowInner_flow_promoted_keep__wg) put(n int) {rt.P("fixture.go:88:44 flowInner_flow_promoted_keep__wg.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__wg struct {
	flowInner_flow_promoted_keep__wg
	w int
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:97:6 ctxWgE")
	o := flowOuter_flow_promoted_keep__wg{flowInner_flow_promoted_keep__wg: flowInner_flow_promoted_keep__wg{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
	ctxGroup.Done()
}

func flow_promoted_keep__wg() {rt.P("fixture.go:113:6 flow_promoted_keep__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowInner_ctrl_1__go struct{ v int }

func (i *flowInner_ctrl_1__go) put(n int) {rt.P("fixture.go:123:32 flowInner_ctrl_1__go.put")
	i.v = n
}

type flowOuter_ctrl_1__go struct {
	flowInner_ctrl_1__go
	w int
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:132:6 ctxGoC")
	o := flowOuter_ctrl_1__go{flowInner_ctrl_1__go: flowInner_ctrl_1__go{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:148:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowInner_ctrl_1__chan struct{ v int }

func (i *flowInner_ctrl_1__chan) put(n int) {rt.P("fixture.go:157:34 flowInner_ctrl_1__chan.put")
	i.v = n
}

type flowOuter_ctrl_1__chan struct {
	flowInner_ctrl_1__chan
	w int
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:166:6 ctxChanC")
	ctxSrc := <-ctxCh
	o := flowOuter_ctrl_1__chan{flowInner_ctrl_1__chan: flowInner_ctrl_1__chan{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:183:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowInner_ctrl_1__wg struct{ v int }

func (i *flowInner_ctrl_1__wg) put(n int) {rt.P("fixture.go:194:32 flowInner_ctrl_1__wg.put")
	i.v = n
}

type flowOuter_ctrl_1__wg struct {
	flowInner_ctrl_1__wg
	w int
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:203:6 ctxWgC")
	o := flowOuter_ctrl_1__wg{flowInner_ctrl_1__wg: flowInner_ctrl_1__wg{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:219:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowInner_flow_promoted_keep_string__go struct{ v string }

func (i *flowInner_flow_promoted_keep_string__go) put(n string) {rt.P("fixture.go:229:51 flowInner_flow_promoted_keep_string__go.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__go struct {
	flowInner_flow_promoted_keep_string__go
	w string
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:238:6 ctxGoSE")
	o := flowOuter_flow_promoted_keep_string__go{flowInner_flow_promoted_keep_string__go: flowInner_flow_promoted_keep_string__go{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func flow_promoted_keep_string__go() {rt.P("fixture.go:254:6 flow_promoted_keep_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowInner_flow_promoted_keep_string__chan struct{ v string }

func (i *flowInner_flow_promoted_keep_string__chan) put(n string) {rt.P("fixture.go:263:53 flowInner_flow_promoted_keep_string__chan.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__chan struct {
	flowInner_flow_promoted_keep_string__chan
	w string
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:272:6 ctxChanSE")
	ctxSrc := <-ctxCh
	o := flowOuter_flow_promoted_keep_string__chan{flowInner_flow_promoted_keep_string__chan: flowInner_flow_promoted_keep_string__chan{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func flow_promoted_keep_string__chan() {rt.P("fixture.go:289:6 flow_promoted_keep_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowInner_flow_promoted_keep_string__wg struct{ v string }

func (i *flowInner_flow_promoted_keep_string__wg) put(n string) {rt.P("fixture.go:300:51 flowInner_flow_promoted_keep_string__wg.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__wg struct {
	flowInner_flow_promoted_keep_string__wg
	w string
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:309:6 ctxWgSE")
	o := flowOuter_flow_promoted_keep_string__wg{flowInner_flow_promoted_keep_string__wg: flowInner_flow_promoted_keep_string__wg{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
	ctxGroup.Done()
}

func flow_promoted_keep_string__wg() {rt.P("fixture.go:325:6 flow_promoted_keep_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowInner_ctrl_2__go struct{ v string }

func (i *flowInner_ctrl_2__go) put(n string) {rt.P("fixture.go:335:32 flowInner_ctrl_2__go.put")
	i.v = n
}

type flowOuter_ctrl_2__go struct {
	flowInner_ctrl_2__go
	w string
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:344:6 ctxGoSC")
	o := flowOuter_ctrl_2__go{flowInner_ctrl_2__go: flowInner_ctrl_2__go{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:360:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowInner_ctrl_2__chan struct{ v string }

func (i *flowInner_ctrl_2__chan) put(n string) {rt.P("fixture.go:369:34 flowInner_ctrl_2__chan.put")
	i.v = n
}

type flowOuter_ctrl_2__chan struct {
	flowInner_ctrl_2__chan
	w string
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:378:6 ctxChanSC")
	ctxSrc := <-ctxCh
	o := flowOuter_ctrl_2__chan{flowInner_ctrl_2__chan: flowInner_ctrl_2__chan{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:395:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowInner_ctrl_2__wg struct{ v string }

func (i *flowInner_ctrl_2__wg) put(n string) {rt.P("fixture.go:406:32 flowInner_ctrl_2__wg.put")
	i.v = n
}

type flowOuter_ctrl_2__wg struct {
	flowInner_ctrl_2__wg
	w string
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:415:6 ctxWgSC")
	o := flowOuter_ctrl_2__wg{flowInner_ctrl_2__wg: flowInner_ctrl_2__wg{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:431:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_promoted_keep__go": flow_promoted_keep__go,
	"flow_promoted_keep__chan": flow_promoted_keep__chan,
	"flow_promoted_keep__wg": flow_promoted_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_promoted_keep_string__go": flow_promoted_keep_string__go,
	"flow_promoted_keep_string__chan": flow_promoted_keep_string__chan,
	"flow_promoted_keep_string__wg": flow_promoted_keep_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
