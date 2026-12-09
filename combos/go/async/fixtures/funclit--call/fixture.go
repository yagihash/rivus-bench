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
	x := 20
	set := func(n int) {rt.P("fixture.go:17:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
	close(ctxDone)
}

func flow_call_store__go() {rt.P("fixture.go:28:6 flow_call_store__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:35:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := 20
	set := func(n int) {rt.P("fixture.go:38:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
	close(ctxDone)
}

func flow_call_store__chan() {rt.P("fixture.go:49:6 flow_call_store__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:58:6 ctxWgE")
	x := 20
	set := func(n int) {rt.P("fixture.go:60:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
	ctxGroup.Done()
}

func flow_call_store__wg() {rt.P("fixture.go:71:6 flow_call_store__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:79:6 ctxGoC")
	x := 20
	set := func(n int) {rt.P("fixture.go:81:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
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
	x := 20
	set := func(n int) {rt.P("fixture.go:102:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:113:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:122:6 ctxWgC")
	x := 20
	set := func(n int) {rt.P("fixture.go:124:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:135:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:143:6 ctxGoSE")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:145:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
	close(ctxDone)
}

func flow_call_store_string__go() {rt.P("fixture.go:156:6 flow_call_store_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:163:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := "c20"
	set := func(n string) {rt.P("fixture.go:166:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
	close(ctxDone)
}

func flow_call_store_string__chan() {rt.P("fixture.go:177:6 flow_call_store_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:186:6 ctxWgSE")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:188:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
	ctxGroup.Done()
}

func flow_call_store_string__wg() {rt.P("fixture.go:199:6 flow_call_store_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:207:6 ctxGoSC")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:209:9 func-lit")
		x = n
	}
	n := "c10"
	u := ctxSrc
	_ = u
	set(n)
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:220:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:227:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c20"
	set := func(n string) {rt.P("fixture.go:230:9 func-lit")
		x = n
	}
	n := "c10"
	u := ctxSrc
	_ = u
	set(n)
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:241:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:250:6 ctxWgSC")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:252:9 func-lit")
		x = n
	}
	n := "c10"
	u := ctxSrc
	_ = u
	set(n)
	sinkString(x)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:263:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_call_store__go": flow_call_store__go,
	"flow_call_store__chan": flow_call_store__chan,
	"flow_call_store__wg": flow_call_store__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_call_store_string__go": flow_call_store_string__go,
	"flow_call_store_string__chan": flow_call_store_string__chan,
	"flow_call_store_string__wg": flow_call_store_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
