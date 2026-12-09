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

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:22:6 ctxGoE")
	o := flow_shadow_inner__go_out{flow_shadow_inner__go_in: flow_shadow_inner__go_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__go_in.v
	}
	ctxRes <- r
}

func flow_shadow_inner__go() {rt.P("fixture.go:33:6 flow_shadow_inner__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flow_shadow_inner__chan_in struct{ v int }

type flow_shadow_inner__chan_out struct {
	flow_shadow_inner__chan_in
	v int
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:48:6 ctxChanE")
	o := flow_shadow_inner__chan_out{flow_shadow_inner__chan_in: flow_shadow_inner__chan_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__chan_in.v
	}
	ctxCh <- r
}

func flow_shadow_inner__chan() {rt.P("fixture.go:59:6 flow_shadow_inner__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_shadow_inner__wg_in struct{ v int }

type flow_shadow_inner__wg_out struct {
	flow_shadow_inner__wg_in
	v int
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:74:6 ctxWgE")
	o := flow_shadow_inner__wg_out{flow_shadow_inner__wg_in: flow_shadow_inner__wg_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__wg_in.v
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_shadow_inner__wg() {rt.P("fixture.go:86:6 flow_shadow_inner__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type ctrl_1__go_in struct{ v int }

type ctrl_1__go_out struct {
	ctrl_1__go_in
	v int
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:104:6 ctxGoC")
	o := ctrl_1__go_out{ctrl_1__go_in: ctrl_1__go_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__go_in.v
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:115:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type ctrl_1__chan_in struct{ v int }

type ctrl_1__chan_out struct {
	ctrl_1__chan_in
	v int
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:130:6 ctxChanC")
	o := ctrl_1__chan_out{ctrl_1__chan_in: ctrl_1__chan_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__chan_in.v
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:141:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_in struct{ v int }

type ctrl_1__wg_out struct {
	ctrl_1__wg_in
	v int
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:156:6 ctxWgC")
	o := ctrl_1__wg_out{ctrl_1__wg_in: ctrl_1__wg_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__wg_in.v
	}
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:168:6 ctrl_1__wg")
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
	"flow_shadow_inner__go": flow_shadow_inner__go,
	"flow_shadow_inner__chan": flow_shadow_inner__chan,
	"flow_shadow_inner__wg": flow_shadow_inner__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
