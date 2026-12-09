package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowVal_flow_receiver_copy__go struct{ n int }

func (c flowVal_flow_receiver_copy__go) get() int {rt.P("fixture.go:17:41 flowVal_flow_receiver_copy__go.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__go) bump(d int) int {rt.P("fixture.go:21:41 flowVal_flow_receiver_copy__go.bump")
	c.n += d
	return c.n
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:26:6 ctxGoE")
	c := flowVal_flow_receiver_copy__go{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxRes <- r
}

func flow_receiver_copy__go() {rt.P("fixture.go:37:6 flow_receiver_copy__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowVal_flow_receiver_copy__chan struct{ n int }

func (c flowVal_flow_receiver_copy__chan) get() int {rt.P("fixture.go:47:43 flowVal_flow_receiver_copy__chan.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__chan) bump(d int) int {rt.P("fixture.go:51:43 flowVal_flow_receiver_copy__chan.bump")
	c.n += d
	return c.n
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:56:6 ctxChanE")
	c := flowVal_flow_receiver_copy__chan{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxCh <- r
}

func flow_receiver_copy__chan() {rt.P("fixture.go:67:6 flow_receiver_copy__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowVal_flow_receiver_copy__wg struct{ n int }

func (c flowVal_flow_receiver_copy__wg) get() int {rt.P("fixture.go:77:41 flowVal_flow_receiver_copy__wg.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__wg) bump(d int) int {rt.P("fixture.go:81:41 flowVal_flow_receiver_copy__wg.bump")
	c.n += d
	return c.n
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:86:6 ctxWgE")
	c := flowVal_flow_receiver_copy__wg{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_receiver_copy__wg() {rt.P("fixture.go:98:6 flow_receiver_copy__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowVal_ctrl_1__go struct{ n int }

func (c flowVal_ctrl_1__go) get() int {rt.P("fixture.go:111:29 flowVal_ctrl_1__go.get")
	return c.n
}

func (c flowVal_ctrl_1__go) bump(d int) int {rt.P("fixture.go:115:29 flowVal_ctrl_1__go.bump")
	c.n += d
	return c.n
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:120:6 ctxGoC")
	c := flowVal_ctrl_1__go{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:131:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowVal_ctrl_1__chan struct{ n int }

func (c flowVal_ctrl_1__chan) get() int {rt.P("fixture.go:141:31 flowVal_ctrl_1__chan.get")
	return c.n
}

func (c flowVal_ctrl_1__chan) bump(d int) int {rt.P("fixture.go:145:31 flowVal_ctrl_1__chan.bump")
	c.n += d
	return c.n
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:150:6 ctxChanC")
	c := flowVal_ctrl_1__chan{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:161:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowVal_ctrl_1__wg struct{ n int }

func (c flowVal_ctrl_1__wg) get() int {rt.P("fixture.go:171:29 flowVal_ctrl_1__wg.get")
	return c.n
}

func (c flowVal_ctrl_1__wg) bump(d int) int {rt.P("fixture.go:175:29 flowVal_ctrl_1__wg.bump")
	c.n += d
	return c.n
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:180:6 ctxWgC")
	c := flowVal_ctrl_1__wg{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:192:6 ctrl_1__wg")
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
	"flow_receiver_copy__go": flow_receiver_copy__go,
	"flow_receiver_copy__chan": flow_receiver_copy__chan,
	"flow_receiver_copy__wg": flow_receiver_copy__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
