package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__go(n int) func() int {rt.P("fixture.go:15:6 flowCounter_flow_returned_capture__go")
	return func() int {rt.P("fixture.go:16:9 func-lit")
		n += 0
		return n
	}
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:22:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__go(a)
	r := c()
	sink(r)
	close(ctxDone)
}

func flow_returned_capture__go() {rt.P("fixture.go:32:6 flow_returned_capture__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowCounter_flow_returned_capture__chan(n int) func() int {rt.P("fixture.go:39:6 flowCounter_flow_returned_capture__chan")
	return func() int {rt.P("fixture.go:40:9 func-lit")
		n += 0
		return n
	}
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:46:6 ctxChanE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__chan(a)
	r := c()
	sink(r)
	close(ctxDone)
}

func flow_returned_capture__chan() {rt.P("fixture.go:57:6 flow_returned_capture__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowCounter_flow_returned_capture__wg(n int) func() int {rt.P("fixture.go:66:6 flowCounter_flow_returned_capture__wg")
	return func() int {rt.P("fixture.go:67:9 func-lit")
		n += 0
		return n
	}
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:73:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__wg(a)
	r := c()
	sink(r)
	ctxGroup.Done()
}

func flow_returned_capture__wg() {rt.P("fixture.go:83:6 flow_returned_capture__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowCounter_ctrl_1__go(n int) func() int {rt.P("fixture.go:91:6 flowCounter_ctrl_1__go")
	return func() int {rt.P("fixture.go:92:9 func-lit")
		n += 0
		return n
	}
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:98:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__go(a)
	r := c()
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:108:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowCounter_ctrl_1__chan(n int) func() int {rt.P("fixture.go:115:6 flowCounter_ctrl_1__chan")
	return func() int {rt.P("fixture.go:116:9 func-lit")
		n += 0
		return n
	}
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:122:6 ctxChanC")
	ctxSrc := <-ctxCh
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__chan(a)
	r := c()
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:133:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowCounter_ctrl_1__wg(n int) func() int {rt.P("fixture.go:142:6 flowCounter_ctrl_1__wg")
	return func() int {rt.P("fixture.go:143:9 func-lit")
		n += 0
		return n
	}
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:149:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__wg(a)
	r := c()
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:159:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowCounter_flow_returned_capture_string__go(n string) func() string {rt.P("fixture.go:167:6 flowCounter_flow_returned_capture_string__go")
	return func() string {rt.P("fixture.go:168:9 func-lit")
		n += ""
		return n
	}
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:174:6 ctxGoSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__go(a)
	r := c()
	sinkString(r)
	close(ctxDone)
}

func flow_returned_capture_string__go() {rt.P("fixture.go:184:6 flow_returned_capture_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowCounter_flow_returned_capture_string__chan(n string) func() string {rt.P("fixture.go:191:6 flowCounter_flow_returned_capture_string__chan")
	return func() string {rt.P("fixture.go:192:9 func-lit")
		n += ""
		return n
	}
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:198:6 ctxChanSE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__chan(a)
	r := c()
	sinkString(r)
	close(ctxDone)
}

func flow_returned_capture_string__chan() {rt.P("fixture.go:209:6 flow_returned_capture_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowCounter_flow_returned_capture_string__wg(n string) func() string {rt.P("fixture.go:218:6 flowCounter_flow_returned_capture_string__wg")
	return func() string {rt.P("fixture.go:219:9 func-lit")
		n += ""
		return n
	}
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:225:6 ctxWgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__wg(a)
	r := c()
	sinkString(r)
	ctxGroup.Done()
}

func flow_returned_capture_string__wg() {rt.P("fixture.go:235:6 flow_returned_capture_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowCounter_ctrl_2__go(n string) func() string {rt.P("fixture.go:243:6 flowCounter_ctrl_2__go")
	return func() string {rt.P("fixture.go:244:9 func-lit")
		n += ""
		return n
	}
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:250:6 ctxGoSC")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__go(a)
	r := c()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:260:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowCounter_ctrl_2__chan(n string) func() string {rt.P("fixture.go:267:6 flowCounter_ctrl_2__chan")
	return func() string {rt.P("fixture.go:268:9 func-lit")
		n += ""
		return n
	}
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:274:6 ctxChanSC")
	ctxSrc := <-ctxCh
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__chan(a)
	r := c()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:285:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowCounter_ctrl_2__wg(n string) func() string {rt.P("fixture.go:294:6 flowCounter_ctrl_2__wg")
	return func() string {rt.P("fixture.go:295:9 func-lit")
		n += ""
		return n
	}
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:301:6 ctxWgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__wg(a)
	r := c()
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:311:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_returned_capture__go": flow_returned_capture__go,
	"flow_returned_capture__chan": flow_returned_capture__chan,
	"flow_returned_capture__wg": flow_returned_capture__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_returned_capture_string__go": flow_returned_capture_string__go,
	"flow_returned_capture_string__chan": flow_returned_capture_string__chan,
	"flow_returned_capture_string__wg": flow_returned_capture_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
