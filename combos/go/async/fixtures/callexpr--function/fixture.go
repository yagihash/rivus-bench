package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_call_first__go(a, b int) int {rt.P("fixture.go:15:6 flowPickflow_call_first__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:22:6 ctxGoE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__go(x, y)
	sink(r)
	close(ctxDone)
}

func flow_call_first__go() {rt.P("fixture.go:32:6 flow_call_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowPickflow_call_first__chan(a, b int) int {rt.P("fixture.go:39:6 flowPickflow_call_first__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:46:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__chan(x, y)
	sink(r)
	close(ctxDone)
}

func flow_call_first__chan() {rt.P("fixture.go:57:6 flow_call_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPickflow_call_first__wg(a, b int) int {rt.P("fixture.go:66:6 flowPickflow_call_first__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:73:6 ctxWgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__wg(x, y)
	sink(r)
	ctxGroup.Done()
}

func flow_call_first__wg() {rt.P("fixture.go:83:6 flow_call_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPickctrl_1__go(a, b int) int {rt.P("fixture.go:91:6 flowPickctrl_1__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:98:6 ctxGoC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__go(x, y)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:108:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowPickctrl_1__chan(a, b int) int {rt.P("fixture.go:115:6 flowPickctrl_1__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:122:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__chan(x, y)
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

func flowPickctrl_1__wg(a, b int) int {rt.P("fixture.go:142:6 flowPickctrl_1__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:149:6 ctxWgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__wg(x, y)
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

func flowPickflow_call_first_string__go(a, b string) string {rt.P("fixture.go:167:6 flowPickflow_call_first_string__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:174:6 ctxGoSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__go(x, y)
	sinkString(r)
	close(ctxDone)
}

func flow_call_first_string__go() {rt.P("fixture.go:184:6 flow_call_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowPickflow_call_first_string__chan(a, b string) string {rt.P("fixture.go:191:6 flowPickflow_call_first_string__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:198:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__chan(x, y)
	sinkString(r)
	close(ctxDone)
}

func flow_call_first_string__chan() {rt.P("fixture.go:209:6 flow_call_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowPickflow_call_first_string__wg(a, b string) string {rt.P("fixture.go:218:6 flowPickflow_call_first_string__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:225:6 ctxWgSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__wg(x, y)
	sinkString(r)
	ctxGroup.Done()
}

func flow_call_first_string__wg() {rt.P("fixture.go:235:6 flow_call_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowPickctrl_2__go(a, b string) string {rt.P("fixture.go:243:6 flowPickctrl_2__go")
	if rt.D() {
		return b
	}
	return a
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:250:6 ctxGoSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__go(x, y)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:260:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowPickctrl_2__chan(a, b string) string {rt.P("fixture.go:267:6 flowPickctrl_2__chan")
	if rt.D() {
		return b
	}
	return a
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:274:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__chan(x, y)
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

func flowPickctrl_2__wg(a, b string) string {rt.P("fixture.go:294:6 flowPickctrl_2__wg")
	if rt.D() {
		return b
	}
	return a
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:301:6 ctxWgSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__wg(x, y)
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
	"flow_call_first__go": flow_call_first__go,
	"flow_call_first__chan": flow_call_first__chan,
	"flow_call_first__wg": flow_call_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_call_first_string__go": flow_call_first_string__go,
	"flow_call_first_string__chan": flow_call_first_string__chan,
	"flow_call_first_string__wg": flow_call_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
