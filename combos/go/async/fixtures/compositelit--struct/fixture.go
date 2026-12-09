package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__go struct{ x, y int }

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:17:6 ctxGoE")
	s := flowPt_flow_struct_first__go{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
	close(ctxDone)
}

func flow_struct_first__go() {rt.P("fixture.go:29:6 flow_struct_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_flow_struct_first__chan struct{ x, y int }

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:38:6 ctxChanE")
	ctxSrc := <-ctxCh
	s := flowPt_flow_struct_first__chan{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
	close(ctxDone)
}

func flow_struct_first__chan() {rt.P("fixture.go:51:6 flow_struct_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_flow_struct_first__wg struct{ x, y int }

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:62:6 ctxWgE")
	s := flowPt_flow_struct_first__wg{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
	ctxGroup.Done()
}

func flow_struct_first__wg() {rt.P("fixture.go:74:6 flow_struct_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_ctrl_1__go struct{ x, y int }

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:84:6 ctxGoC")
	s := flowPt_ctrl_1__go{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:96:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_ctrl_1__chan struct{ x, y int }

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:105:6 ctxChanC")
	ctxSrc := <-ctxCh
	s := flowPt_ctrl_1__chan{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:118:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_ctrl_1__wg struct{ x, y int }

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:129:6 ctxWgC")
	s := flowPt_ctrl_1__wg{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:141:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_flow_struct_first_string__go struct{ x, y string }

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:151:6 ctxGoSE")
	s := flowPt_flow_struct_first_string__go{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
	close(ctxDone)
}

func flow_struct_first_string__go() {rt.P("fixture.go:163:6 flow_struct_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_flow_struct_first_string__chan struct{ x, y string }

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:172:6 ctxChanSE")
	ctxSrc := <-ctxCh
	s := flowPt_flow_struct_first_string__chan{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
	close(ctxDone)
}

func flow_struct_first_string__chan() {rt.P("fixture.go:185:6 flow_struct_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_flow_struct_first_string__wg struct{ x, y string }

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:196:6 ctxWgSE")
	s := flowPt_flow_struct_first_string__wg{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_struct_first_string__wg() {rt.P("fixture.go:208:6 flow_struct_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowPt_ctrl_2__go struct{ x, y string }

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:218:6 ctxGoSC")
	s := flowPt_ctrl_2__go{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:230:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowPt_ctrl_2__chan struct{ x, y string }

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:239:6 ctxChanSC")
	ctxSrc := <-ctxCh
	s := flowPt_ctrl_2__chan{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:252:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowPt_ctrl_2__wg struct{ x, y string }

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:263:6 ctxWgSC")
	s := flowPt_ctrl_2__wg{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:275:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_struct_first__go": flow_struct_first__go,
	"flow_struct_first__chan": flow_struct_first__chan,
	"flow_struct_first__wg": flow_struct_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_struct_first_string__go": flow_struct_first_string__go,
	"flow_struct_first_string__chan": flow_struct_first_string__chan,
	"flow_struct_first_string__wg": flow_struct_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
