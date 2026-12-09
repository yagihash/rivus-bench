package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__go(n int) func() int {rt.P("fixture.go:15:6 flowCounter_flow_returned_capture__go")
	return func() int {rt.P("fixture.go:16:9 func-lit")
		n += 0
		return n
	}
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:22:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__go(a)
	r := c()
	ctxRes <- r
}

func flow_returned_capture__go() {rt.P("fixture.go:31:6 flow_returned_capture__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowCounter_flow_returned_capture__chan(n int) func() int {rt.P("fixture.go:39:6 flowCounter_flow_returned_capture__chan")
	return func() int {rt.P("fixture.go:40:9 func-lit")
		n += 0
		return n
	}
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:46:6 ctxChanE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__chan(a)
	r := c()
	ctxCh <- r
}

func flow_returned_capture__chan() {rt.P("fixture.go:55:6 flow_returned_capture__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowCounter_flow_returned_capture__wg(n int) func() int {rt.P("fixture.go:63:6 flowCounter_flow_returned_capture__wg")
	return func() int {rt.P("fixture.go:64:9 func-lit")
		n += 0
		return n
	}
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:70:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__wg(a)
	r := c()
	*ctxOut = r
	ctxGroup.Done()
}

func flow_returned_capture__wg() {rt.P("fixture.go:80:6 flow_returned_capture__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowCounter_ctrl_1__go(n int) func() int {rt.P("fixture.go:91:6 flowCounter_ctrl_1__go")
	return func() int {rt.P("fixture.go:92:9 func-lit")
		n += 0
		return n
	}
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:98:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__go(a)
	r := c()
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:107:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowCounter_ctrl_1__chan(n int) func() int {rt.P("fixture.go:115:6 flowCounter_ctrl_1__chan")
	return func() int {rt.P("fixture.go:116:9 func-lit")
		n += 0
		return n
	}
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:122:6 ctxChanC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__chan(a)
	r := c()
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:131:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowCounter_ctrl_1__wg(n int) func() int {rt.P("fixture.go:139:6 flowCounter_ctrl_1__wg")
	return func() int {rt.P("fixture.go:140:9 func-lit")
		n += 0
		return n
	}
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:146:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__wg(a)
	r := c()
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
	"flow_returned_capture__go": flow_returned_capture__go,
	"flow_returned_capture__chan": flow_returned_capture__chan,
	"flow_returned_capture__wg": flow_returned_capture__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
