package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPtr_flow_receiver_keep__go struct{ n int }

func (c *flowPtr_flow_receiver_keep__go) set(v int) {rt.P("fixture.go:17:42 flowPtr_flow_receiver_keep__go.set")
	c.n = v
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:21:6 ctxGoE")
	c := flowPtr_flow_receiver_keep__go{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	ctxRes <- r
}

func flow_receiver_keep__go() {rt.P("fixture.go:33:6 flow_receiver_keep__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__chan struct{ n int }

func (c *flowPtr_flow_receiver_keep__chan) set(v int) {rt.P("fixture.go:43:44 flowPtr_flow_receiver_keep__chan.set")
	c.n = v
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:47:6 ctxChanE")
	c := flowPtr_flow_receiver_keep__chan{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	ctxCh <- r
}

func flow_receiver_keep__chan() {rt.P("fixture.go:59:6 flow_receiver_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__wg struct{ n int }

func (c *flowPtr_flow_receiver_keep__wg) set(v int) {rt.P("fixture.go:69:42 flowPtr_flow_receiver_keep__wg.set")
	c.n = v
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:73:6 ctxWgE")
	c := flowPtr_flow_receiver_keep__wg{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	*ctxOut = r
	ctxGroup.Done()
}

func flow_receiver_keep__wg() {rt.P("fixture.go:86:6 flow_receiver_keep__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowPtr_ctrl_1__go struct{ n int }

func (c *flowPtr_ctrl_1__go) set(v int) {rt.P("fixture.go:99:30 flowPtr_ctrl_1__go.set")
	c.n = v
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:103:6 ctxGoC")
	c := flowPtr_ctrl_1__go{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:115:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowPtr_ctrl_1__chan struct{ n int }

func (c *flowPtr_ctrl_1__chan) set(v int) {rt.P("fixture.go:125:32 flowPtr_ctrl_1__chan.set")
	c.n = v
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:129:6 ctxChanC")
	c := flowPtr_ctrl_1__chan{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:141:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowPtr_ctrl_1__wg struct{ n int }

func (c *flowPtr_ctrl_1__wg) set(v int) {rt.P("fixture.go:151:30 flowPtr_ctrl_1__wg.set")
	c.n = v
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:155:6 ctxWgC")
	c := flowPtr_ctrl_1__wg{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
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
	"flow_receiver_keep__go": flow_receiver_keep__go,
	"flow_receiver_keep__chan": flow_receiver_keep__chan,
	"flow_receiver_keep__wg": flow_receiver_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
