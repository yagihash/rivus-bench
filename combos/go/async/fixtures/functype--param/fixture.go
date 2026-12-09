package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_param_call__go_apply(f func(int) int, n int) int {rt.P("fixture.go:15:6 flow_param_call__go_apply")
	return f(n)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:19:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:23:7 func-lit")
		return n
	}
	r := flow_param_call__go_apply(f, x)
	sink(r)
	close(ctxDone)
}

func flow_param_call__go() {rt.P("fixture.go:31:6 flow_param_call__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_param_call__chan_apply(f func(int) int, n int) int {rt.P("fixture.go:38:6 flow_param_call__chan_apply")
	return f(n)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:42:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:47:7 func-lit")
		return n
	}
	r := flow_param_call__chan_apply(f, x)
	sink(r)
	close(ctxDone)
}

func flow_param_call__chan() {rt.P("fixture.go:55:6 flow_param_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_param_call__wg_apply(f func(int) int, n int) int {rt.P("fixture.go:64:6 flow_param_call__wg_apply")
	return f(n)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:68:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:72:7 func-lit")
		return n
	}
	r := flow_param_call__wg_apply(f, x)
	sink(r)
	ctxGroup.Done()
}

func flow_param_call__wg() {rt.P("fixture.go:80:6 flow_param_call__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_apply(f func(int) int, n int) int {rt.P("fixture.go:88:6 ctrl_1__go_apply")
	return f(n)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:92:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:96:7 func-lit")
		return n
	}
	r := ctrl_1__go_apply(f, x)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:104:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_apply(f func(int) int, n int) int {rt.P("fixture.go:111:6 ctrl_1__chan_apply")
	return f(n)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:115:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:120:7 func-lit")
		return n
	}
	r := ctrl_1__chan_apply(f, x)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:128:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_apply(f func(int) int, n int) int {rt.P("fixture.go:137:6 ctrl_1__wg_apply")
	return f(n)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:141:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:145:7 func-lit")
		return n
	}
	r := ctrl_1__wg_apply(f, x)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:153:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_param_call_string__go_apply(f func(string) string, n string) string {rt.P("fixture.go:161:6 flow_param_call_string__go_apply")
	return f(n)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:165:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:169:7 func-lit")
		return n
	}
	r := flow_param_call_string__go_apply(f, x)
	sinkString(r)
	close(ctxDone)
}

func flow_param_call_string__go() {rt.P("fixture.go:177:6 flow_param_call_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_param_call_string__chan_apply(f func(string) string, n string) string {rt.P("fixture.go:184:6 flow_param_call_string__chan_apply")
	return f(n)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:188:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:193:7 func-lit")
		return n
	}
	r := flow_param_call_string__chan_apply(f, x)
	sinkString(r)
	close(ctxDone)
}

func flow_param_call_string__chan() {rt.P("fixture.go:201:6 flow_param_call_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_param_call_string__wg_apply(f func(string) string, n string) string {rt.P("fixture.go:210:6 flow_param_call_string__wg_apply")
	return f(n)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:214:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:218:7 func-lit")
		return n
	}
	r := flow_param_call_string__wg_apply(f, x)
	sinkString(r)
	ctxGroup.Done()
}

func flow_param_call_string__wg() {rt.P("fixture.go:226:6 flow_param_call_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_apply(f func(string) string, n string) string {rt.P("fixture.go:234:6 ctrl_2__go_apply")
	return f(n)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:238:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:242:7 func-lit")
		return n
	}
	r := ctrl_2__go_apply(f, x)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:250:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_apply(f func(string) string, n string) string {rt.P("fixture.go:257:6 ctrl_2__chan_apply")
	return f(n)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:261:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:266:7 func-lit")
		return n
	}
	r := ctrl_2__chan_apply(f, x)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:274:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_apply(f func(string) string, n string) string {rt.P("fixture.go:283:6 ctrl_2__wg_apply")
	return f(n)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:287:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:291:7 func-lit")
		return n
	}
	r := ctrl_2__wg_apply(f, x)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:299:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_param_call__go": flow_param_call__go,
	"flow_param_call__chan": flow_param_call__chan,
	"flow_param_call__wg": flow_param_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_param_call_string__go": flow_param_call_string__go,
	"flow_param_call_string__chan": flow_param_call_string__chan,
	"flow_param_call_string__wg": flow_param_call_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
