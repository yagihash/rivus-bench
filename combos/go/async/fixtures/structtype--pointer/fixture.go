package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_pointer_keep__go_in struct{ v int }

type flow_pointer_keep__go_out struct{ *flow_pointer_keep__go_in }

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:19:6 ctxGoE")
	in := &flow_pointer_keep__go_in{v: ctxSrc}
	o := flow_pointer_keep__go_out{flow_pointer_keep__go_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func flow_pointer_keep__go() {rt.P("fixture.go:33:6 flow_pointer_keep__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flow_pointer_keep__chan_in struct{ v int }

type flow_pointer_keep__chan_out struct{ *flow_pointer_keep__chan_in }

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:44:6 ctxChanE")
	ctxSrc := <-ctxCh
	in := &flow_pointer_keep__chan_in{v: ctxSrc}
	o := flow_pointer_keep__chan_out{flow_pointer_keep__chan_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func flow_pointer_keep__chan() {rt.P("fixture.go:59:6 flow_pointer_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_pointer_keep__wg_in struct{ v int }

type flow_pointer_keep__wg_out struct{ *flow_pointer_keep__wg_in }

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:72:6 ctxWgE")
	in := &flow_pointer_keep__wg_in{v: ctxSrc}
	o := flow_pointer_keep__wg_out{flow_pointer_keep__wg_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
	ctxGroup.Done()
}

func flow_pointer_keep__wg() {rt.P("fixture.go:86:6 flow_pointer_keep__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_in struct{ v int }

type ctrl_1__go_out struct{ *ctrl_1__go_in }

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:98:6 ctxGoC")
	in := &ctrl_1__go_in{v: 10}
	o := ctrl_1__go_out{ctrl_1__go_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:112:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_in struct{ v int }

type ctrl_1__chan_out struct{ *ctrl_1__chan_in }

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:123:6 ctxChanC")
	ctxSrc := <-ctxCh
	in := &ctrl_1__chan_in{v: 10}
	o := ctrl_1__chan_out{ctrl_1__chan_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:138:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_in struct{ v int }

type ctrl_1__wg_out struct{ *ctrl_1__wg_in }

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:151:6 ctxWgC")
	in := &ctrl_1__wg_in{v: 10}
	o := ctrl_1__wg_out{ctrl_1__wg_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:165:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_pointer_keep_string__go_in struct{ v string }

type flow_pointer_keep_string__go_out struct{ *flow_pointer_keep_string__go_in }

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:177:6 ctxGoSE")
	in := &flow_pointer_keep_string__go_in{v: ctxSrc}
	o := flow_pointer_keep_string__go_out{flow_pointer_keep_string__go_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func flow_pointer_keep_string__go() {rt.P("fixture.go:191:6 flow_pointer_keep_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_pointer_keep_string__chan_in struct{ v string }

type flow_pointer_keep_string__chan_out struct{ *flow_pointer_keep_string__chan_in }

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:202:6 ctxChanSE")
	ctxSrc := <-ctxCh
	in := &flow_pointer_keep_string__chan_in{v: ctxSrc}
	o := flow_pointer_keep_string__chan_out{flow_pointer_keep_string__chan_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func flow_pointer_keep_string__chan() {rt.P("fixture.go:217:6 flow_pointer_keep_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_pointer_keep_string__wg_in struct{ v string }

type flow_pointer_keep_string__wg_out struct{ *flow_pointer_keep_string__wg_in }

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:230:6 ctxWgSE")
	in := &flow_pointer_keep_string__wg_in{v: ctxSrc}
	o := flow_pointer_keep_string__wg_out{flow_pointer_keep_string__wg_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
	ctxGroup.Done()
}

func flow_pointer_keep_string__wg() {rt.P("fixture.go:244:6 flow_pointer_keep_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_in struct{ v string }

type ctrl_2__go_out struct{ *ctrl_2__go_in }

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:256:6 ctxGoSC")
	in := &ctrl_2__go_in{v: "c10"}
	o := ctrl_2__go_out{ctrl_2__go_in: in}
	c := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:270:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_in struct{ v string }

type ctrl_2__chan_out struct{ *ctrl_2__chan_in }

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:281:6 ctxChanSC")
	ctxSrc := <-ctxCh
	in := &ctrl_2__chan_in{v: "c10"}
	o := ctrl_2__chan_out{ctrl_2__chan_in: in}
	c := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:296:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_in struct{ v string }

type ctrl_2__wg_out struct{ *ctrl_2__wg_in }

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:309:6 ctxWgSC")
	in := &ctrl_2__wg_in{v: "c10"}
	o := ctrl_2__wg_out{ctrl_2__wg_in: in}
	c := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:323:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_pointer_keep__go": flow_pointer_keep__go,
	"flow_pointer_keep__chan": flow_pointer_keep__chan,
	"flow_pointer_keep__wg": flow_pointer_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_pointer_keep_string__go": flow_pointer_keep_string__go,
	"flow_pointer_keep_string__chan": flow_pointer_keep_string__chan,
	"flow_pointer_keep_string__wg": flow_pointer_keep_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
