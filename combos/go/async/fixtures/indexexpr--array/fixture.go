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
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
	close(ctxDone)
}

func flow_array_first__go() {rt.P("fixture.go:34:6 flow_array_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:41:6 ctxChanE")
	ctxSrc := <-ctxCh
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
	close(ctxDone)
}

func flow_array_first__chan() {rt.P("fixture.go:61:6 flow_array_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:70:6 ctxWgE")
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
	ctxGroup.Done()
}

func flow_array_first__wg() {rt.P("fixture.go:89:6 flow_array_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:97:6 ctxGoC")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:116:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:123:6 ctxChanC")
	ctxSrc := <-ctxCh
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:143:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:152:6 ctxWgC")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:171:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:179:6 ctxGoSE")
	var a [2]string
	a[0] = ctxSrc
	a[1] = "c20"
	c := "c30"
	u := "c40"
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
	close(ctxDone)
}

func flow_array_first_string__go() {rt.P("fixture.go:198:6 flow_array_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:205:6 ctxChanSE")
	ctxSrc := <-ctxCh
	var a [2]string
	a[0] = ctxSrc
	a[1] = "c20"
	c := "c30"
	u := "c40"
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
	close(ctxDone)
}

func flow_array_first_string__chan() {rt.P("fixture.go:225:6 flow_array_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:234:6 ctxWgSE")
	var a [2]string
	a[0] = ctxSrc
	a[1] = "c20"
	c := "c30"
	u := "c40"
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_array_first_string__wg() {rt.P("fixture.go:253:6 flow_array_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:261:6 ctxGoSC")
	var a [2]string
	a[0] = "c10"
	a[1] = "c20"
	c := "c30"
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:280:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:287:6 ctxChanSC")
	ctxSrc := <-ctxCh
	var a [2]string
	a[0] = "c10"
	a[1] = "c20"
	c := "c30"
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:307:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:316:6 ctxWgSC")
	var a [2]string
	a[0] = "c10"
	a[1] = "c20"
	c := "c30"
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:335:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_array_first__go": flow_array_first__go,
	"flow_array_first__chan": flow_array_first__chan,
	"flow_array_first__wg": flow_array_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_array_first_string__go": flow_array_first_string__go,
	"flow_array_first_string__chan": flow_array_first_string__chan,
	"flow_array_first_string__wg": flow_array_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
