package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_return_named__go(a, b int) (r int) {rt.P("fixture.go:15:6 flowPickflow_return_named__go")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:23:6 ctxGoE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__go(x, y)
	sink(r)
	close(ctxDone)
}

func flow_return_named__go() {rt.P("fixture.go:33:6 flow_return_named__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowPickflow_return_named__chan(a, b int) (r int) {rt.P("fixture.go:40:6 flowPickflow_return_named__chan")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:48:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__chan(x, y)
	sink(r)
	close(ctxDone)
}

func flow_return_named__chan() {rt.P("fixture.go:59:6 flow_return_named__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPickflow_return_named__wg(a, b int) (r int) {rt.P("fixture.go:68:6 flowPickflow_return_named__wg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:76:6 ctxWgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__wg(x, y)
	sink(r)
	ctxGroup.Done()
}

func flow_return_named__wg() {rt.P("fixture.go:86:6 flow_return_named__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPickctrl_1__go(a, b int) (r int) {rt.P("fixture.go:94:6 flowPickctrl_1__go")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:102:6 ctxGoC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__go(x, y)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:112:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowPickctrl_1__chan(a, b int) (r int) {rt.P("fixture.go:119:6 flowPickctrl_1__chan")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:127:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__chan(x, y)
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

func flowPickctrl_1__wg(a, b int) (r int) {rt.P("fixture.go:147:6 flowPickctrl_1__wg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:155:6 ctxWgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__wg(x, y)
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

func flowPickflow_return_named_string__go(a, b string) (r string) {rt.P("fixture.go:173:6 flowPickflow_return_named_string__go")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:181:6 ctxGoSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__go(x, y)
	sinkString(r)
	close(ctxDone)
}

func flow_return_named_string__go() {rt.P("fixture.go:191:6 flow_return_named_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowPickflow_return_named_string__chan(a, b string) (r string) {rt.P("fixture.go:198:6 flowPickflow_return_named_string__chan")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:206:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__chan(x, y)
	sinkString(r)
	close(ctxDone)
}

func flow_return_named_string__chan() {rt.P("fixture.go:217:6 flow_return_named_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPickflow_return_named_string__wg(a, b string) (r string) {rt.P("fixture.go:226:6 flowPickflow_return_named_string__wg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:234:6 ctxWgSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__wg(x, y)
	sinkString(r)
	ctxGroup.Done()
}

func flow_return_named_string__wg() {rt.P("fixture.go:244:6 flow_return_named_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPickctrl_2__go(a, b string) (r string) {rt.P("fixture.go:252:6 flowPickctrl_2__go")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:260:6 ctxGoSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__go(x, y)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:270:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowPickctrl_2__chan(a, b string) (r string) {rt.P("fixture.go:277:6 flowPickctrl_2__chan")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:285:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__chan(x, y)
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

func flowPickctrl_2__wg(a, b string) (r string) {rt.P("fixture.go:305:6 flowPickctrl_2__wg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:313:6 ctxWgSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__wg(x, y)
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
	"flow_return_named__go": flow_return_named__go,
	"flow_return_named__chan": flow_return_named__chan,
	"flow_return_named__wg": flow_return_named__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_return_named_string__go": flow_return_named_string__go,
	"flow_return_named_string__chan": flow_return_named_string__chan,
	"flow_return_named_string__wg": flow_return_named_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
