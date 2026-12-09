package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_keep__go struct{ x, y int }

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:17:6 ctxGoE")
	s := flowPt_flow_field_keep__go{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	ctxRes <- r
}

func flow_field_keep__go() {rt.P("fixture.go:29:6 flow_field_keep__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowPt_flow_field_keep__chan struct{ x, y int }

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:39:6 ctxChanE")
	s := flowPt_flow_field_keep__chan{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	ctxCh <- r
}

func flow_field_keep__chan() {rt.P("fixture.go:51:6 flow_field_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowPt_flow_field_keep__wg struct{ x, y int }

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:61:6 ctxWgE")
	s := flowPt_flow_field_keep__wg{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	*ctxOut = r
	ctxGroup.Done()
}

func flow_field_keep__wg() {rt.P("fixture.go:74:6 flow_field_keep__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowPt_ctrl_1__go struct{ x, y int }

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:87:6 ctxGoC")
	s := flowPt_ctrl_1__go{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:99:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowPt_ctrl_1__chan struct{ x, y int }

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:109:6 ctxChanC")
	s := flowPt_ctrl_1__chan{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:121:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowPt_ctrl_1__wg struct{ x, y int }

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:131:6 ctxWgC")
	s := flowPt_ctrl_1__wg{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:144:6 ctrl_1__wg")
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
	"flow_field_keep__go": flow_field_keep__go,
	"flow_field_keep__chan": flow_field_keep__chan,
	"flow_field_keep__wg": flow_field_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
