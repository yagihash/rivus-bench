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

func ctxGoI(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:24:6 ctxGoI")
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
	ctxRes <- r
}

func flow_left__go() {rt.P("fixture.go:38:6 flow_left__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoI(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanI(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:46:6 ctxChanI")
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
	ctxCh <- r
}

func flow_left__chan() {rt.P("fixture.go:60:6 flow_left__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanI(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgI(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:68:6 ctxWgI")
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
	*ctxOut = r
	ctxGroup.Done()
}

func flow_left__wg() {rt.P("fixture.go:83:6 flow_left__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:94:6 ctxGoC")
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
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:108:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:116:6 ctxChanC")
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
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:130:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:138:6 ctxWgC")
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
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:153:6 ctrl_1__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_left__go": flow_left__go,
	"flow_left__chan": flow_left__chan,
	"flow_left__wg": flow_left__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
