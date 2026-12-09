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

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:26:6 ctxGoE")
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
	ctxRes <- r
}

func flow_promoted_keep__go() {rt.P("fixture.go:41:6 flow_promoted_keep__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowInner_flow_promoted_keep__chan struct{ v int }

func (i *flowInner_flow_promoted_keep__chan) put(n int) {rt.P("fixture.go:51:46 flowInner_flow_promoted_keep__chan.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__chan struct {
	flowInner_flow_promoted_keep__chan
	w int
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:60:6 ctxChanE")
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
	ctxCh <- r
}

func flow_promoted_keep__chan() {rt.P("fixture.go:75:6 flow_promoted_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowInner_flow_promoted_keep__wg struct{ v int }

func (i *flowInner_flow_promoted_keep__wg) put(n int) {rt.P("fixture.go:85:44 flowInner_flow_promoted_keep__wg.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__wg struct {
	flowInner_flow_promoted_keep__wg
	w int
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:94:6 ctxWgE")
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
	*ctxOut = r
	ctxGroup.Done()
}

func flow_promoted_keep__wg() {rt.P("fixture.go:110:6 flow_promoted_keep__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowInner_ctrl_1__go struct{ v int }

func (i *flowInner_ctrl_1__go) put(n int) {rt.P("fixture.go:123:32 flowInner_ctrl_1__go.put")
	i.v = n
}

type flowOuter_ctrl_1__go struct {
	flowInner_ctrl_1__go
	w int
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:132:6 ctxGoC")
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
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:147:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowInner_ctrl_1__chan struct{ v int }

func (i *flowInner_ctrl_1__chan) put(n int) {rt.P("fixture.go:157:34 flowInner_ctrl_1__chan.put")
	i.v = n
}

type flowOuter_ctrl_1__chan struct {
	flowInner_ctrl_1__chan
	w int
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:166:6 ctxChanC")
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
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:181:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowInner_ctrl_1__wg struct{ v int }

func (i *flowInner_ctrl_1__wg) put(n int) {rt.P("fixture.go:191:32 flowInner_ctrl_1__wg.put")
	i.v = n
}

type flowOuter_ctrl_1__wg struct {
	flowInner_ctrl_1__wg
	w int
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:200:6 ctxWgC")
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
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:216:6 ctrl_1__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_promoted_keep__go": flow_promoted_keep__go,
	"flow_promoted_keep__chan": flow_promoted_keep__chan,
	"flow_promoted_keep__wg": flow_promoted_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
