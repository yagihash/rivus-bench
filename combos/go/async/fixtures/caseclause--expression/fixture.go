package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:15:6 ctxGoE")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_case_match__go() {rt.P("fixture.go:34:6 flow_case_match__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:41:6 ctxChanE")
	ctxSrc := <-ctxCh
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_case_match__chan() {rt.P("fixture.go:61:6 flow_case_match__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:70:6 ctxWgE")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
	ctxGroup.Done()
}

func flow_case_match__wg() {rt.P("fixture.go:89:6 flow_case_match__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:97:6 ctxGoI")
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_case_expr__go() {rt.P("fixture.go:116:6 flow_case_expr__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:123:6 ctxChanI")
	ctxSrc := <-ctxCh
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func flow_case_expr__chan() {rt.P("fixture.go:143:6 flow_case_expr__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:152:6 ctxWgI")
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
	ctxGroup.Done()
}

func flow_case_expr__wg() {rt.P("fixture.go:171:6 flow_case_expr__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:179:6 ctxGoC")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:198:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:205:6 ctxChanC")
	ctxSrc := <-ctxCh
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:225:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:234:6 ctxWgC")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:253:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:261:6 ctxGoSE")
	t := 0
	k := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = ctxSrc
	default:
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_case_match_string__go() {rt.P("fixture.go:280:6 flow_case_match_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:287:6 ctxChanSE")
	ctxSrc := <-ctxCh
	t := 0
	k := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = ctxSrc
	default:
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func flow_case_match_string__chan() {rt.P("fixture.go:307:6 flow_case_match_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:316:6 ctxWgSE")
	t := 0
	k := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = ctxSrc
	default:
		r = "c20"
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_case_match_string__wg() {rt.P("fixture.go:335:6 flow_case_match_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:343:6 ctxGoSC")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = "c10"
	default:
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:362:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:369:6 ctxChanSC")
	ctxSrc := <-ctxCh
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = "c10"
	default:
		r = "c20"
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:389:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:398:6 ctxWgSC")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = "c10"
	default:
		r = "c20"
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:417:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_case_match__go": flow_case_match__go,
	"flow_case_match__chan": flow_case_match__chan,
	"flow_case_match__wg": flow_case_match__wg,
	"flow_case_expr__go": flow_case_expr__go,
	"flow_case_expr__chan": flow_case_expr__chan,
	"flow_case_expr__wg": flow_case_expr__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_case_match_string__go": flow_case_match_string__go,
	"flow_case_match_string__chan": flow_case_match_string__chan,
	"flow_case_match_string__wg": flow_case_match_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
