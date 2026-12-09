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
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
	close(ctxDone)
}

func flow_define_old__go() {rt.P("fixture.go:34:6 flow_define_old__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:41:6 ctxChanE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
	close(ctxDone)
}

func flow_define_old__chan() {rt.P("fixture.go:61:6 flow_define_old__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:70:6 ctxWgE")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
	ctxGroup.Done()
}

func flow_define_old__wg() {rt.P("fixture.go:89:6 flow_define_old__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:97:6 ctxGoC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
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
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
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
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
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
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
	close(ctxDone)
}

func flow_define_old_string__go() {rt.P("fixture.go:198:6 flow_define_old_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:205:6 ctxChanSE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
	close(ctxDone)
}

func flow_define_old_string__chan() {rt.P("fixture.go:225:6 flow_define_old_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:234:6 ctxWgSE")
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_define_old_string__wg() {rt.P("fixture.go:253:6 flow_define_old_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:261:6 ctxGoSC")
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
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
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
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
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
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
	"flow_define_old__go": flow_define_old__go,
	"flow_define_old__chan": flow_define_old__chan,
	"flow_define_old__wg": flow_define_old__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_define_old_string__go": flow_define_old_string__go,
	"flow_define_old_string__chan": flow_define_old_string__chan,
	"flow_define_old_string__wg": flow_define_old_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
