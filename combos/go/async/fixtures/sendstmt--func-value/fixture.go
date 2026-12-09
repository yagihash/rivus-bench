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
	k := ctxSrc
	f := func() int {rt.P("fixture.go:17:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
	close(ctxDone)
}

func flow_func_captured__go() {rt.P("fixture.go:30:6 flow_func_captured__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:37:6 ctxChanE")
	ctxSrc := <-ctxCh
	k := ctxSrc
	f := func() int {rt.P("fixture.go:40:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
	close(ctxDone)
}

func flow_func_captured__chan() {rt.P("fixture.go:53:6 flow_func_captured__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:62:6 ctxWgE")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:64:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
	ctxGroup.Done()
}

func flow_func_captured__wg() {rt.P("fixture.go:77:6 flow_func_captured__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:85:6 ctxGoC")
	k := 10
	f := func() int {rt.P("fixture.go:87:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:100:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:107:6 ctxChanC")
	ctxSrc := <-ctxCh
	k := 10
	f := func() int {rt.P("fixture.go:110:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:123:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:132:6 ctxWgC")
	k := 10
	f := func() int {rt.P("fixture.go:134:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:147:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:155:6 ctxGoSE")
	k := ctxSrc
	f := func() string {rt.P("fixture.go:157:7 func-lit")
		return k
	}
	u := "c20"
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
	close(ctxDone)
}

func flow_func_captured_string__go() {rt.P("fixture.go:170:6 flow_func_captured_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:177:6 ctxChanSE")
	ctxSrc := <-ctxCh
	k := ctxSrc
	f := func() string {rt.P("fixture.go:180:7 func-lit")
		return k
	}
	u := "c20"
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
	close(ctxDone)
}

func flow_func_captured_string__chan() {rt.P("fixture.go:193:6 flow_func_captured_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:202:6 ctxWgSE")
	k := ctxSrc
	f := func() string {rt.P("fixture.go:204:7 func-lit")
		return k
	}
	u := "c20"
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
	ctxGroup.Done()
}

func flow_func_captured_string__wg() {rt.P("fixture.go:217:6 flow_func_captured_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:225:6 ctxGoSC")
	k := "c10"
	f := func() string {rt.P("fixture.go:227:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:240:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:247:6 ctxChanSC")
	ctxSrc := <-ctxCh
	k := "c10"
	f := func() string {rt.P("fixture.go:250:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:263:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:272:6 ctxWgSC")
	k := "c10"
	f := func() string {rt.P("fixture.go:274:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:287:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_func_captured__go": flow_func_captured__go,
	"flow_func_captured__chan": flow_func_captured__chan,
	"flow_func_captured__wg": flow_func_captured__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_func_captured_string__go": flow_func_captured_string__go,
	"flow_func_captured_string__chan": flow_func_captured_string__chan,
	"flow_func_captured_string__wg": flow_func_captured_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
