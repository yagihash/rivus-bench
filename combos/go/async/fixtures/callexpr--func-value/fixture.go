package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_value_first__go(a, b int) int {rt.P("fixture.go:15:6 flowPickflow_value_first__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:22:6 ctxGoE")
	f := flowPickflow_value_first__go
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
	close(ctxDone)
}

func flow_value_first__go() {rt.P("fixture.go:33:6 flow_value_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowPickflow_value_first__chan(a, b int) int {rt.P("fixture.go:40:6 flowPickflow_value_first__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:47:6 ctxChanE")
	ctxSrc := <-ctxCh
	f := flowPickflow_value_first__chan
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
	close(ctxDone)
}

func flow_value_first__chan() {rt.P("fixture.go:59:6 flow_value_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPickflow_value_first__wg(a, b int) int {rt.P("fixture.go:68:6 flowPickflow_value_first__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:75:6 ctxWgE")
	f := flowPickflow_value_first__wg
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
	ctxGroup.Done()
}

func flow_value_first__wg() {rt.P("fixture.go:86:6 flow_value_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPickctrl_1__go(a, b int) int {rt.P("fixture.go:94:6 flowPickctrl_1__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:101:6 ctxGoC")
	f := flowPickctrl_1__go
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:112:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowPickctrl_1__chan(a, b int) int {rt.P("fixture.go:119:6 flowPickctrl_1__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:126:6 ctxChanC")
	ctxSrc := <-ctxCh
	f := flowPickctrl_1__chan
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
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

func flowPickctrl_1__wg(a, b int) int {rt.P("fixture.go:147:6 flowPickctrl_1__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:154:6 ctxWgC")
	f := flowPickctrl_1__wg
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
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

func flowPickflow_value_first_string__go(a, b string) string {rt.P("fixture.go:173:6 flowPickflow_value_first_string__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:180:6 ctxGoSE")
	f := flowPickflow_value_first_string__go
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
	close(ctxDone)
}

func flow_value_first_string__go() {rt.P("fixture.go:191:6 flow_value_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowPickflow_value_first_string__chan(a, b string) string {rt.P("fixture.go:198:6 flowPickflow_value_first_string__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:205:6 ctxChanSE")
	ctxSrc := <-ctxCh
	f := flowPickflow_value_first_string__chan
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
	close(ctxDone)
}

func flow_value_first_string__chan() {rt.P("fixture.go:217:6 flow_value_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPickflow_value_first_string__wg(a, b string) string {rt.P("fixture.go:226:6 flowPickflow_value_first_string__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:233:6 ctxWgSE")
	f := flowPickflow_value_first_string__wg
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
	ctxGroup.Done()
}

func flow_value_first_string__wg() {rt.P("fixture.go:244:6 flow_value_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPickctrl_2__go(a, b string) string {rt.P("fixture.go:252:6 flowPickctrl_2__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:259:6 ctxGoSC")
	f := flowPickctrl_2__go
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:270:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowPickctrl_2__chan(a, b string) string {rt.P("fixture.go:277:6 flowPickctrl_2__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:284:6 ctxChanSC")
	ctxSrc := <-ctxCh
	f := flowPickctrl_2__chan
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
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

func flowPickctrl_2__wg(a, b string) string {rt.P("fixture.go:305:6 flowPickctrl_2__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:312:6 ctxWgSC")
	f := flowPickctrl_2__wg
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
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
	"flow_value_first__go": flow_value_first__go,
	"flow_value_first__chan": flow_value_first__chan,
	"flow_value_first__wg": flow_value_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_value_first_string__go": flow_value_first_string__go,
	"flow_value_first_string__chan": flow_value_first_string__chan,
	"flow_value_first_string__wg": flow_value_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
