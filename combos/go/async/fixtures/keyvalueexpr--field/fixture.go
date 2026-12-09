package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_key__go struct{ x, y int }

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:17:6 ctxGoE")
	s := flowPt_flow_field_key__go{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
	close(ctxDone)
}

func flow_field_key__go() {rt.P("fixture.go:24:6 flow_field_key__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_flow_field_key__chan struct{ x, y int }

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:33:6 ctxChanE")
	ctxSrc := <-ctxCh
	s := flowPt_flow_field_key__chan{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
	close(ctxDone)
}

func flow_field_key__chan() {rt.P("fixture.go:41:6 flow_field_key__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_flow_field_key__wg struct{ x, y int }

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:52:6 ctxWgE")
	s := flowPt_flow_field_key__wg{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
	ctxGroup.Done()
}

func flow_field_key__wg() {rt.P("fixture.go:59:6 flow_field_key__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_ctrl_1__go struct{ x, y int }

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:69:6 ctxGoC")
	s := flowPt_ctrl_1__go{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:76:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_ctrl_1__chan struct{ x, y int }

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:85:6 ctxChanC")
	ctxSrc := <-ctxCh
	s := flowPt_ctrl_1__chan{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:93:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_ctrl_1__wg struct{ x, y int }

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:104:6 ctxWgC")
	s := flowPt_ctrl_1__wg{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:111:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_flow_field_key_string__go struct{ x, y string }

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:121:6 ctxGoSE")
	s := flowPt_flow_field_key_string__go{y: ctxSrc, x: "c20"}
	r := s.y
	sinkString(r)
	close(ctxDone)
}

func flow_field_key_string__go() {rt.P("fixture.go:128:6 flow_field_key_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_flow_field_key_string__chan struct{ x, y string }

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:137:6 ctxChanSE")
	ctxSrc := <-ctxCh
	s := flowPt_flow_field_key_string__chan{y: ctxSrc, x: "c20"}
	r := s.y
	sinkString(r)
	close(ctxDone)
}

func flow_field_key_string__chan() {rt.P("fixture.go:145:6 flow_field_key_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_flow_field_key_string__wg struct{ x, y string }

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:156:6 ctxWgSE")
	s := flowPt_flow_field_key_string__wg{y: ctxSrc, x: "c20"}
	r := s.y
	sinkString(r)
	ctxGroup.Done()
}

func flow_field_key_string__wg() {rt.P("fixture.go:163:6 flow_field_key_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_ctrl_2__go struct{ x, y string }

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:173:6 ctxGoSC")
	s := flowPt_ctrl_2__go{y: "c10", x: ctxSrc}
	r := s.y
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:180:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_ctrl_2__chan struct{ x, y string }

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:189:6 ctxChanSC")
	ctxSrc := <-ctxCh
	s := flowPt_ctrl_2__chan{y: "c10", x: ctxSrc}
	r := s.y
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:197:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_ctrl_2__wg struct{ x, y string }

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:208:6 ctxWgSC")
	s := flowPt_ctrl_2__wg{y: "c10", x: ctxSrc}
	r := s.y
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:215:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_field_key__go": flow_field_key__go,
	"flow_field_key__chan": flow_field_key__chan,
	"flow_field_key__wg": flow_field_key__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_field_key_string__go": flow_field_key_string__go,
	"flow_field_key_string__chan": flow_field_key_string__chan,
	"flow_field_key_string__wg": flow_field_key_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
