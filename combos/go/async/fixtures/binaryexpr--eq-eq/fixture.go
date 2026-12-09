package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowKeyint(v int) int {rt.P("fixture.go:15:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("fixture.go:19:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:24:6 ctxGoI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_left__go() {rt.P("fixture.go:39:6 flow_left__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:46:6 ctxChanI")
	ctxSrc := <-ctxCh
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_left__chan() {rt.P("fixture.go:62:6 flow_left__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:71:6 ctxWgI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func flow_left__wg() {rt.P("fixture.go:86:6 flow_left__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:94:6 ctxGoC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:109:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:116:6 ctxChanC")
	ctxSrc := <-ctxCh
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:132:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:141:6 ctxWgC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:156:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSI(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:164:6 ctxGoSI")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_left_string__go() {rt.P("fixture.go:179:6 flow_left_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSI(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSI(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:186:6 ctxChanSI")
	ctxSrc := <-ctxCh
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_left_string__chan() {rt.P("fixture.go:202:6 flow_left_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSI(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:211:6 ctxWgSI")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func flow_left_string__wg() {rt.P("fixture.go:226:6 flow_left_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:234:6 ctxGoSC")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:249:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:256:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:272:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:281:6 ctxWgSC")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:296:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_left__go": flow_left__go,
	"flow_left__chan": flow_left__chan,
	"flow_left__wg": flow_left__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_left_string__go": flow_left_string__go,
	"flow_left_string__chan": flow_left_string__chan,
	"flow_left_string__wg": flow_left_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
