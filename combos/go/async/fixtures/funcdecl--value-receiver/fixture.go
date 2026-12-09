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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:26:6 ctxGoE")
	c := flowVal_flow_receiver_copy__go{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
	close(ctxDone)
}

func flow_receiver_copy__go() {rt.P("fixture.go:38:6 flow_receiver_copy__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowVal_flow_receiver_copy__chan struct{ n int }

func (c flowVal_flow_receiver_copy__chan) get() int {rt.P("fixture.go:47:43 flowVal_flow_receiver_copy__chan.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__chan) bump(d int) int {rt.P("fixture.go:51:43 flowVal_flow_receiver_copy__chan.bump")
	c.n += d
	return c.n
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:56:6 ctxChanE")
	ctxSrc := <-ctxCh
	c := flowVal_flow_receiver_copy__chan{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
	close(ctxDone)
}

func flow_receiver_copy__chan() {rt.P("fixture.go:69:6 flow_receiver_copy__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowVal_flow_receiver_copy__wg struct{ n int }

func (c flowVal_flow_receiver_copy__wg) get() int {rt.P("fixture.go:80:41 flowVal_flow_receiver_copy__wg.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__wg) bump(d int) int {rt.P("fixture.go:84:41 flowVal_flow_receiver_copy__wg.bump")
	c.n += d
	return c.n
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:89:6 ctxWgE")
	c := flowVal_flow_receiver_copy__wg{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
	ctxGroup.Done()
}

func flow_receiver_copy__wg() {rt.P("fixture.go:101:6 flow_receiver_copy__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowVal_ctrl_1__go struct{ n int }

func (c flowVal_ctrl_1__go) get() int {rt.P("fixture.go:111:29 flowVal_ctrl_1__go.get")
	return c.n
}

func (c flowVal_ctrl_1__go) bump(d int) int {rt.P("fixture.go:115:29 flowVal_ctrl_1__go.bump")
	c.n += d
	return c.n
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:120:6 ctxGoC")
	c := flowVal_ctrl_1__go{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:132:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowVal_ctrl_1__chan struct{ n int }

func (c flowVal_ctrl_1__chan) get() int {rt.P("fixture.go:141:31 flowVal_ctrl_1__chan.get")
	return c.n
}

func (c flowVal_ctrl_1__chan) bump(d int) int {rt.P("fixture.go:145:31 flowVal_ctrl_1__chan.bump")
	c.n += d
	return c.n
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:150:6 ctxChanC")
	ctxSrc := <-ctxCh
	c := flowVal_ctrl_1__chan{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:163:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowVal_ctrl_1__wg struct{ n int }

func (c flowVal_ctrl_1__wg) get() int {rt.P("fixture.go:174:29 flowVal_ctrl_1__wg.get")
	return c.n
}

func (c flowVal_ctrl_1__wg) bump(d int) int {rt.P("fixture.go:178:29 flowVal_ctrl_1__wg.bump")
	c.n += d
	return c.n
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:183:6 ctxWgC")
	c := flowVal_ctrl_1__wg{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:195:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowVal_flow_receiver_copy_string__go struct{ n string }

func (c flowVal_flow_receiver_copy_string__go) get() string {rt.P("fixture.go:205:48 flowVal_flow_receiver_copy_string__go.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__go) bump(d string) string {rt.P("fixture.go:209:48 flowVal_flow_receiver_copy_string__go.bump")
	c.n += d
	return c.n
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:214:6 ctxGoSE")
	c := flowVal_flow_receiver_copy_string__go{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
	close(ctxDone)
}

func flow_receiver_copy_string__go() {rt.P("fixture.go:226:6 flow_receiver_copy_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowVal_flow_receiver_copy_string__chan struct{ n string }

func (c flowVal_flow_receiver_copy_string__chan) get() string {rt.P("fixture.go:235:50 flowVal_flow_receiver_copy_string__chan.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__chan) bump(d string) string {rt.P("fixture.go:239:50 flowVal_flow_receiver_copy_string__chan.bump")
	c.n += d
	return c.n
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:244:6 ctxChanSE")
	ctxSrc := <-ctxCh
	c := flowVal_flow_receiver_copy_string__chan{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
	close(ctxDone)
}

func flow_receiver_copy_string__chan() {rt.P("fixture.go:257:6 flow_receiver_copy_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowVal_flow_receiver_copy_string__wg struct{ n string }

func (c flowVal_flow_receiver_copy_string__wg) get() string {rt.P("fixture.go:268:48 flowVal_flow_receiver_copy_string__wg.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__wg) bump(d string) string {rt.P("fixture.go:272:48 flowVal_flow_receiver_copy_string__wg.bump")
	c.n += d
	return c.n
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:277:6 ctxWgSE")
	c := flowVal_flow_receiver_copy_string__wg{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_receiver_copy_string__wg() {rt.P("fixture.go:289:6 flow_receiver_copy_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowVal_ctrl_2__go struct{ n string }

func (c flowVal_ctrl_2__go) get() string {rt.P("fixture.go:299:29 flowVal_ctrl_2__go.get")
	return c.n
}

func (c flowVal_ctrl_2__go) bump(d string) string {rt.P("fixture.go:303:29 flowVal_ctrl_2__go.bump")
	c.n += d
	return c.n
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:308:6 ctxGoSC")
	c := flowVal_ctrl_2__go{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:320:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowVal_ctrl_2__chan struct{ n string }

func (c flowVal_ctrl_2__chan) get() string {rt.P("fixture.go:329:31 flowVal_ctrl_2__chan.get")
	return c.n
}

func (c flowVal_ctrl_2__chan) bump(d string) string {rt.P("fixture.go:333:31 flowVal_ctrl_2__chan.bump")
	c.n += d
	return c.n
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:338:6 ctxChanSC")
	ctxSrc := <-ctxCh
	c := flowVal_ctrl_2__chan{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:351:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowVal_ctrl_2__wg struct{ n string }

func (c flowVal_ctrl_2__wg) get() string {rt.P("fixture.go:362:29 flowVal_ctrl_2__wg.get")
	return c.n
}

func (c flowVal_ctrl_2__wg) bump(d string) string {rt.P("fixture.go:366:29 flowVal_ctrl_2__wg.bump")
	c.n += d
	return c.n
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:371:6 ctxWgSC")
	c := flowVal_ctrl_2__wg{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:383:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_receiver_copy__go": flow_receiver_copy__go,
	"flow_receiver_copy__chan": flow_receiver_copy__chan,
	"flow_receiver_copy__wg": flow_receiver_copy__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_receiver_copy_string__go": flow_receiver_copy_string__go,
	"flow_receiver_copy_string__chan": flow_receiver_copy_string__chan,
	"flow_receiver_copy_string__wg": flow_receiver_copy_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
