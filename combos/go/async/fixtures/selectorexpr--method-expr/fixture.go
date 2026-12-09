package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_expr_receiver__go struct{ base int }

func (a flowAcc_flow_expr_receiver__go) add(n int) int {rt.P("fixture.go:17:41 flowAcc_flow_expr_receiver__go.add")
	return a.base + n
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:21:6 ctxGoE")
	acc := flowAcc_flow_expr_receiver__go{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__go.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
	close(ctxDone)
}

func flow_expr_receiver__go() {rt.P("fixture.go:32:6 flow_expr_receiver__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flowAcc_flow_expr_receiver__chan struct{ base int }

func (a flowAcc_flow_expr_receiver__chan) add(n int) int {rt.P("fixture.go:41:43 flowAcc_flow_expr_receiver__chan.add")
	return a.base + n
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:45:6 ctxChanE")
	ctxSrc := <-ctxCh
	acc := flowAcc_flow_expr_receiver__chan{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__chan.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
	close(ctxDone)
}

func flow_expr_receiver__chan() {rt.P("fixture.go:57:6 flow_expr_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAcc_flow_expr_receiver__wg struct{ base int }

func (a flowAcc_flow_expr_receiver__wg) add(n int) int {rt.P("fixture.go:68:41 flowAcc_flow_expr_receiver__wg.add")
	return a.base + n
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:72:6 ctxWgE")
	acc := flowAcc_flow_expr_receiver__wg{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__wg.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
	ctxGroup.Done()
}

func flow_expr_receiver__wg() {rt.P("fixture.go:83:6 flow_expr_receiver__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowAcc_ctrl_1__go struct{ base int }

func (a flowAcc_ctrl_1__go) add(n int) int {rt.P("fixture.go:93:29 flowAcc_ctrl_1__go.add")
	return a.base + n
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:97:6 ctxGoC")
	acc := flowAcc_ctrl_1__go{base: 10}
	f := flowAcc_ctrl_1__go.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:108:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type flowAcc_ctrl_1__chan struct{ base int }

func (a flowAcc_ctrl_1__chan) add(n int) int {rt.P("fixture.go:117:31 flowAcc_ctrl_1__chan.add")
	return a.base + n
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:121:6 ctxChanC")
	ctxSrc := <-ctxCh
	acc := flowAcc_ctrl_1__chan{base: 10}
	f := flowAcc_ctrl_1__chan.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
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

type flowAcc_ctrl_1__wg struct{ base int }

func (a flowAcc_ctrl_1__wg) add(n int) int {rt.P("fixture.go:144:29 flowAcc_ctrl_1__wg.add")
	return a.base + n
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:148:6 ctxWgC")
	acc := flowAcc_ctrl_1__wg{base: 10}
	f := flowAcc_ctrl_1__wg.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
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

type flowAcc_flow_expr_receiver_string__go struct{ base string }

func (a flowAcc_flow_expr_receiver_string__go) add(n string) string {rt.P("fixture.go:169:48 flowAcc_flow_expr_receiver_string__go.add")
	return a.base + n
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:173:6 ctxGoSE")
	acc := flowAcc_flow_expr_receiver_string__go{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__go.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
	close(ctxDone)
}

func flow_expr_receiver_string__go() {rt.P("fixture.go:184:6 flow_expr_receiver_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flowAcc_flow_expr_receiver_string__chan struct{ base string }

func (a flowAcc_flow_expr_receiver_string__chan) add(n string) string {rt.P("fixture.go:193:50 flowAcc_flow_expr_receiver_string__chan.add")
	return a.base + n
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:197:6 ctxChanSE")
	ctxSrc := <-ctxCh
	acc := flowAcc_flow_expr_receiver_string__chan{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__chan.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
	close(ctxDone)
}

func flow_expr_receiver_string__chan() {rt.P("fixture.go:209:6 flow_expr_receiver_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flowAcc_flow_expr_receiver_string__wg struct{ base string }

func (a flowAcc_flow_expr_receiver_string__wg) add(n string) string {rt.P("fixture.go:220:48 flowAcc_flow_expr_receiver_string__wg.add")
	return a.base + n
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:224:6 ctxWgSE")
	acc := flowAcc_flow_expr_receiver_string__wg{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__wg.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
	ctxGroup.Done()
}

func flow_expr_receiver_string__wg() {rt.P("fixture.go:235:6 flow_expr_receiver_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flowAcc_ctrl_2__go struct{ base string }

func (a flowAcc_ctrl_2__go) add(n string) string {rt.P("fixture.go:245:29 flowAcc_ctrl_2__go.add")
	return a.base + n
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:249:6 ctxGoSC")
	acc := flowAcc_ctrl_2__go{base: "c10"}
	f := flowAcc_ctrl_2__go.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:260:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type flowAcc_ctrl_2__chan struct{ base string }

func (a flowAcc_ctrl_2__chan) add(n string) string {rt.P("fixture.go:269:31 flowAcc_ctrl_2__chan.add")
	return a.base + n
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:273:6 ctxChanSC")
	ctxSrc := <-ctxCh
	acc := flowAcc_ctrl_2__chan{base: "c10"}
	f := flowAcc_ctrl_2__chan.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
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

type flowAcc_ctrl_2__wg struct{ base string }

func (a flowAcc_ctrl_2__wg) add(n string) string {rt.P("fixture.go:296:29 flowAcc_ctrl_2__wg.add")
	return a.base + n
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:300:6 ctxWgSC")
	acc := flowAcc_ctrl_2__wg{base: "c10"}
	f := flowAcc_ctrl_2__wg.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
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
	"flow_expr_receiver__go": flow_expr_receiver__go,
	"flow_expr_receiver__chan": flow_expr_receiver__chan,
	"flow_expr_receiver__wg": flow_expr_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_expr_receiver_string__go": flow_expr_receiver_string__go,
	"flow_expr_receiver_string__chan": flow_expr_receiver_string__chan,
	"flow_expr_receiver_string__wg": flow_expr_receiver_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
