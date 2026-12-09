package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("fixture.go:15:6 flowApply")
	return f(a)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:19:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:23:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
	close(ctxDone)
}

func flow_generic_call__go() {rt.P("fixture.go:31:6 flow_generic_call__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:38:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:43:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
	close(ctxDone)
}

func flow_generic_call__chan() {rt.P("fixture.go:51:6 flow_generic_call__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:60:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:64:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
	ctxGroup.Done()
}

func flow_generic_call__wg() {rt.P("fixture.go:72:6 flow_generic_call__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:80:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:84:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:92:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:99:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:104:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:112:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:121:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:125:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:133:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:141:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:145:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
	close(ctxDone)
}

func flow_generic_call_string__go() {rt.P("fixture.go:153:6 flow_generic_call_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:160:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:165:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
	close(ctxDone)
}

func flow_generic_call_string__chan() {rt.P("fixture.go:173:6 flow_generic_call_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:182:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:186:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
	ctxGroup.Done()
}

func flow_generic_call_string__wg() {rt.P("fixture.go:194:6 flow_generic_call_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:202:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:206:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:214:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:221:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:226:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:234:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:243:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:247:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:255:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_generic_call__go": flow_generic_call__go,
	"flow_generic_call__chan": flow_generic_call__chan,
	"flow_generic_call__wg": flow_generic_call__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_generic_call_string__go": flow_generic_call_string__go,
	"flow_generic_call_string__chan": flow_generic_call_string__chan,
	"flow_generic_call_string__wg": flow_generic_call_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
