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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:17:6 ctxGoE")
	s := flowPt_flow_field_keep__go{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	close(ctxDone)
}

func flow_field_keep__go() {rt.P("fixture.go:30:6 flow_field_keep__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_flow_field_keep__chan struct{ x, y int }

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:39:6 ctxChanE")
	ctxSrc := <-ctxCh
	s := flowPt_flow_field_keep__chan{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	close(ctxDone)
}

func flow_field_keep__chan() {rt.P("fixture.go:53:6 flow_field_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_flow_field_keep__wg struct{ x, y int }

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:64:6 ctxWgE")
	s := flowPt_flow_field_keep__wg{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	ctxGroup.Done()
}

func flow_field_keep__wg() {rt.P("fixture.go:77:6 flow_field_keep__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_ctrl_1__go struct{ x, y int }

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:87:6 ctxGoC")
	s := flowPt_ctrl_1__go{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:100:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_ctrl_1__chan struct{ x, y int }

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:109:6 ctxChanC")
	ctxSrc := <-ctxCh
	s := flowPt_ctrl_1__chan{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:123:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_ctrl_1__wg struct{ x, y int }

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:134:6 ctxWgC")
	s := flowPt_ctrl_1__wg{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:147:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_flow_field_keep_string__go struct{ x, y string }

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:157:6 ctxGoSE")
	s := flowPt_flow_field_keep_string__go{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	close(ctxDone)
}

func flow_field_keep_string__go() {rt.P("fixture.go:170:6 flow_field_keep_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_flow_field_keep_string__chan struct{ x, y string }

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:179:6 ctxChanSE")
	ctxSrc := <-ctxCh
	s := flowPt_flow_field_keep_string__chan{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	close(ctxDone)
}

func flow_field_keep_string__chan() {rt.P("fixture.go:193:6 flow_field_keep_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_flow_field_keep_string__wg struct{ x, y string }

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:204:6 ctxWgSE")
	s := flowPt_flow_field_keep_string__wg{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	ctxGroup.Done()
}

func flow_field_keep_string__wg() {rt.P("fixture.go:217:6 flow_field_keep_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_ctrl_2__go struct{ x, y string }

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:227:6 ctxGoSC")
	s := flowPt_ctrl_2__go{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:240:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_ctrl_2__chan struct{ x, y string }

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:249:6 ctxChanSC")
	ctxSrc := <-ctxCh
	s := flowPt_ctrl_2__chan{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:263:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_ctrl_2__wg struct{ x, y string }

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:274:6 ctxWgSC")
	s := flowPt_ctrl_2__wg{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:287:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_field_keep__go": flow_field_keep__go,
	"flow_field_keep__chan": flow_field_keep__chan,
	"flow_field_keep__wg": flow_field_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_field_keep_string__go": flow_field_keep_string__go,
	"flow_field_keep_string__chan": flow_field_keep_string__chan,
	"flow_field_keep_string__wg": flow_field_keep_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
