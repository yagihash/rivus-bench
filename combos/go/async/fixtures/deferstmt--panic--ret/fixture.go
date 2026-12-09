package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__go_recover(a int) (r int) {rt.P("fixture.go:15:6 flow_panic_value__go_recover")
	defer func() {rt.P("fixture.go:16:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:23:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__go_recover(a)
	ctxRes <- r
}

func flow_panic_value__go() {rt.P("fixture.go:31:6 flow_panic_value__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_panic_value__chan_recover(a int) (r int) {rt.P("fixture.go:39:6 flow_panic_value__chan_recover")
	defer func() {rt.P("fixture.go:40:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:47:6 ctxChanE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__chan_recover(a)
	ctxCh <- r
}

func flow_panic_value__chan() {rt.P("fixture.go:55:6 flow_panic_value__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_panic_value__wg_recover(a int) (r int) {rt.P("fixture.go:63:6 flow_panic_value__wg_recover")
	defer func() {rt.P("fixture.go:64:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:71:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__wg_recover(a)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_panic_value__wg() {rt.P("fixture.go:80:6 flow_panic_value__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_recover(a int) (r int) {rt.P("fixture.go:91:6 ctrl_1__go_recover")
	defer func() {rt.P("fixture.go:92:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:99:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__go_recover(a)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:107:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_recover(a int) (r int) {rt.P("fixture.go:115:6 ctrl_1__chan_recover")
	defer func() {rt.P("fixture.go:116:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:123:6 ctxChanC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__chan_recover(a)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:131:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_recover(a int) (r int) {rt.P("fixture.go:139:6 ctrl_1__wg_recover")
	defer func() {rt.P("fixture.go:140:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:147:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__wg_recover(a)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:156:6 ctrl_1__wg")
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
	"flow_panic_value__go": flow_panic_value__go,
	"flow_panic_value__chan": flow_panic_value__chan,
	"flow_panic_value__wg": flow_panic_value__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
