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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:21:6 ctxGoE")
	c := flowPtr_flow_receiver_keep__go{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
	close(ctxDone)
}

func flow_receiver_keep__go() {rt.P("fixture.go:34:6 flow_receiver_keep__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowPtr_flow_receiver_keep__chan struct{ n int }

func (c *flowPtr_flow_receiver_keep__chan) set(v int) {rt.P("fixture.go:43:44 flowPtr_flow_receiver_keep__chan.set")
	c.n = v
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:47:6 ctxChanE")
	ctxSrc := <-ctxCh
	c := flowPtr_flow_receiver_keep__chan{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
	close(ctxDone)
}

func flow_receiver_keep__chan() {rt.P("fixture.go:61:6 flow_receiver_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPtr_flow_receiver_keep__wg struct{ n int }

func (c *flowPtr_flow_receiver_keep__wg) set(v int) {rt.P("fixture.go:72:42 flowPtr_flow_receiver_keep__wg.set")
	c.n = v
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:76:6 ctxWgE")
	c := flowPtr_flow_receiver_keep__wg{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
	ctxGroup.Done()
}

func flow_receiver_keep__wg() {rt.P("fixture.go:89:6 flow_receiver_keep__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPtr_ctrl_1__go struct{ n int }

func (c *flowPtr_ctrl_1__go) set(v int) {rt.P("fixture.go:99:30 flowPtr_ctrl_1__go.set")
	c.n = v
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:103:6 ctxGoC")
	c := flowPtr_ctrl_1__go{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:116:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowPtr_ctrl_1__chan struct{ n int }

func (c *flowPtr_ctrl_1__chan) set(v int) {rt.P("fixture.go:125:32 flowPtr_ctrl_1__chan.set")
	c.n = v
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:129:6 ctxChanC")
	ctxSrc := <-ctxCh
	c := flowPtr_ctrl_1__chan{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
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

type flowPtr_ctrl_1__wg struct{ n int }

func (c *flowPtr_ctrl_1__wg) set(v int) {rt.P("fixture.go:154:30 flowPtr_ctrl_1__wg.set")
	c.n = v
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:158:6 ctxWgC")
	c := flowPtr_ctrl_1__wg{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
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

type flowPtr_flow_receiver_keep_string__go struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__go) set(v string) {rt.P("fixture.go:181:49 flowPtr_flow_receiver_keep_string__go.set")
	c.n = v
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:185:6 ctxGoSE")
	c := flowPtr_flow_receiver_keep_string__go{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
	close(ctxDone)
}

func flow_receiver_keep_string__go() {rt.P("fixture.go:198:6 flow_receiver_keep_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowPtr_flow_receiver_keep_string__chan struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__chan) set(v string) {rt.P("fixture.go:207:51 flowPtr_flow_receiver_keep_string__chan.set")
	c.n = v
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:211:6 ctxChanSE")
	ctxSrc := <-ctxCh
	c := flowPtr_flow_receiver_keep_string__chan{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
	close(ctxDone)
}

func flow_receiver_keep_string__chan() {rt.P("fixture.go:225:6 flow_receiver_keep_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPtr_flow_receiver_keep_string__wg struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__wg) set(v string) {rt.P("fixture.go:236:49 flowPtr_flow_receiver_keep_string__wg.set")
	c.n = v
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:240:6 ctxWgSE")
	c := flowPtr_flow_receiver_keep_string__wg{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
	ctxGroup.Done()
}

func flow_receiver_keep_string__wg() {rt.P("fixture.go:253:6 flow_receiver_keep_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPtr_ctrl_2__go struct{ n string }

func (c *flowPtr_ctrl_2__go) set(v string) {rt.P("fixture.go:263:30 flowPtr_ctrl_2__go.set")
	c.n = v
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:267:6 ctxGoSC")
	c := flowPtr_ctrl_2__go{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:280:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowPtr_ctrl_2__chan struct{ n string }

func (c *flowPtr_ctrl_2__chan) set(v string) {rt.P("fixture.go:289:32 flowPtr_ctrl_2__chan.set")
	c.n = v
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:293:6 ctxChanSC")
	ctxSrc := <-ctxCh
	c := flowPtr_ctrl_2__chan{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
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

type flowPtr_ctrl_2__wg struct{ n string }

func (c *flowPtr_ctrl_2__wg) set(v string) {rt.P("fixture.go:318:30 flowPtr_ctrl_2__wg.set")
	c.n = v
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:322:6 ctxWgSC")
	c := flowPtr_ctrl_2__wg{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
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
	"flow_receiver_keep__go": flow_receiver_keep__go,
	"flow_receiver_keep__chan": flow_receiver_keep__chan,
	"flow_receiver_keep__wg": flow_receiver_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_receiver_keep_string__go": flow_receiver_keep_string__go,
	"flow_receiver_keep_string__chan": flow_receiver_keep_string__chan,
	"flow_receiver_keep_string__wg": flow_receiver_keep_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
