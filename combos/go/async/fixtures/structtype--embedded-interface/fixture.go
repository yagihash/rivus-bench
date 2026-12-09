package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_embedded_receiver__go_get interface{ get() int }

type flow_embedded_receiver__go_impl struct{ n int }

func (x flow_embedded_receiver__go_impl) get() int {rt.P("fixture.go:19:42 flow_embedded_receiver__go_impl.get")
	return x.n
}

type flow_embedded_receiver__go_holder struct{ flow_embedded_receiver__go_get }

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:25:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__go_holder{flow_embedded_receiver__go_get: flow_embedded_receiver__go_impl{n: x}}
	r := h.get()
	sink(r)
	close(ctxDone)
}

func flow_embedded_receiver__go() {rt.P("fixture.go:35:6 flow_embedded_receiver__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flow_embedded_receiver__chan_get interface{ get() int }

type flow_embedded_receiver__chan_impl struct{ n int }

func (x flow_embedded_receiver__chan_impl) get() int {rt.P("fixture.go:46:44 flow_embedded_receiver__chan_impl.get")
	return x.n
}

type flow_embedded_receiver__chan_holder struct{ flow_embedded_receiver__chan_get }

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:52:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__chan_holder{flow_embedded_receiver__chan_get: flow_embedded_receiver__chan_impl{n: x}}
	r := h.get()
	sink(r)
	close(ctxDone)
}

func flow_embedded_receiver__chan() {rt.P("fixture.go:63:6 flow_embedded_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_embedded_receiver__wg_get interface{ get() int }

type flow_embedded_receiver__wg_impl struct{ n int }

func (x flow_embedded_receiver__wg_impl) get() int {rt.P("fixture.go:76:42 flow_embedded_receiver__wg_impl.get")
	return x.n
}

type flow_embedded_receiver__wg_holder struct{ flow_embedded_receiver__wg_get }

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:82:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__wg_holder{flow_embedded_receiver__wg_get: flow_embedded_receiver__wg_impl{n: x}}
	r := h.get()
	sink(r)
	ctxGroup.Done()
}

func flow_embedded_receiver__wg() {rt.P("fixture.go:92:6 flow_embedded_receiver__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_get interface{ get() int }

type ctrl_1__go_impl struct{ n int }

func (x ctrl_1__go_impl) get() int {rt.P("fixture.go:104:26 ctrl_1__go_impl.get")
	return x.n
}

type ctrl_1__go_holder struct{ ctrl_1__go_get }

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:110:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__go_holder{ctrl_1__go_get: ctrl_1__go_impl{n: x}}
	r := h.get()
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:120:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_get interface{ get() int }

type ctrl_1__chan_impl struct{ n int }

func (x ctrl_1__chan_impl) get() int {rt.P("fixture.go:131:28 ctrl_1__chan_impl.get")
	return x.n
}

type ctrl_1__chan_holder struct{ ctrl_1__chan_get }

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:137:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__chan_holder{ctrl_1__chan_get: ctrl_1__chan_impl{n: x}}
	r := h.get()
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:148:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_get interface{ get() int }

type ctrl_1__wg_impl struct{ n int }

func (x ctrl_1__wg_impl) get() int {rt.P("fixture.go:161:26 ctrl_1__wg_impl.get")
	return x.n
}

type ctrl_1__wg_holder struct{ ctrl_1__wg_get }

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:167:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__wg_holder{ctrl_1__wg_get: ctrl_1__wg_impl{n: x}}
	r := h.get()
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:177:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_embedded_receiver_string__go_get interface{ get() string }

type flow_embedded_receiver_string__go_impl struct{ n string }

func (x flow_embedded_receiver_string__go_impl) get() string {rt.P("fixture.go:189:49 flow_embedded_receiver_string__go_impl.get")
	return x.n
}

type flow_embedded_receiver_string__go_holder struct{ flow_embedded_receiver_string__go_get }

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:195:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__go_holder{flow_embedded_receiver_string__go_get: flow_embedded_receiver_string__go_impl{n: x}}
	r := h.get()
	sinkString(r)
	close(ctxDone)
}

func flow_embedded_receiver_string__go() {rt.P("fixture.go:205:6 flow_embedded_receiver_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_embedded_receiver_string__chan_get interface{ get() string }

type flow_embedded_receiver_string__chan_impl struct{ n string }

func (x flow_embedded_receiver_string__chan_impl) get() string {rt.P("fixture.go:216:51 flow_embedded_receiver_string__chan_impl.get")
	return x.n
}

type flow_embedded_receiver_string__chan_holder struct{ flow_embedded_receiver_string__chan_get }

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:222:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__chan_holder{flow_embedded_receiver_string__chan_get: flow_embedded_receiver_string__chan_impl{n: x}}
	r := h.get()
	sinkString(r)
	close(ctxDone)
}

func flow_embedded_receiver_string__chan() {rt.P("fixture.go:233:6 flow_embedded_receiver_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_embedded_receiver_string__wg_get interface{ get() string }

type flow_embedded_receiver_string__wg_impl struct{ n string }

func (x flow_embedded_receiver_string__wg_impl) get() string {rt.P("fixture.go:246:49 flow_embedded_receiver_string__wg_impl.get")
	return x.n
}

type flow_embedded_receiver_string__wg_holder struct{ flow_embedded_receiver_string__wg_get }

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:252:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__wg_holder{flow_embedded_receiver_string__wg_get: flow_embedded_receiver_string__wg_impl{n: x}}
	r := h.get()
	sinkString(r)
	ctxGroup.Done()
}

func flow_embedded_receiver_string__wg() {rt.P("fixture.go:262:6 flow_embedded_receiver_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_get interface{ get() string }

type ctrl_2__go_impl struct{ n string }

func (x ctrl_2__go_impl) get() string {rt.P("fixture.go:274:26 ctrl_2__go_impl.get")
	return x.n
}

type ctrl_2__go_holder struct{ ctrl_2__go_get }

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:280:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__go_holder{ctrl_2__go_get: ctrl_2__go_impl{n: x}}
	r := h.get()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:290:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_get interface{ get() string }

type ctrl_2__chan_impl struct{ n string }

func (x ctrl_2__chan_impl) get() string {rt.P("fixture.go:301:28 ctrl_2__chan_impl.get")
	return x.n
}

type ctrl_2__chan_holder struct{ ctrl_2__chan_get }

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:307:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__chan_holder{ctrl_2__chan_get: ctrl_2__chan_impl{n: x}}
	r := h.get()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:318:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_get interface{ get() string }

type ctrl_2__wg_impl struct{ n string }

func (x ctrl_2__wg_impl) get() string {rt.P("fixture.go:331:26 ctrl_2__wg_impl.get")
	return x.n
}

type ctrl_2__wg_holder struct{ ctrl_2__wg_get }

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:337:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__wg_holder{ctrl_2__wg_get: ctrl_2__wg_impl{n: x}}
	r := h.get()
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:347:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_embedded_receiver__go": flow_embedded_receiver__go,
	"flow_embedded_receiver__chan": flow_embedded_receiver__chan,
	"flow_embedded_receiver__wg": flow_embedded_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_embedded_receiver_string__go": flow_embedded_receiver_string__go,
	"flow_embedded_receiver_string__chan": flow_embedded_receiver_string__chan,
	"flow_embedded_receiver_string__wg": flow_embedded_receiver_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
