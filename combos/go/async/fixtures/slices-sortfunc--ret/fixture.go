package main

import (
	"slices"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sortfunc_moved__go_big() int {rt.P("fixture.go:16:6 flow_sortfunc_moved__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:24:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__go_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:29:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	ctxRes <- r
}

func flow_sortfunc_moved__go() {rt.P("fixture.go:42:6 flow_sortfunc_moved__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_sortfunc_moved__chan_big() int {rt.P("fixture.go:50:6 flow_sortfunc_moved__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:58:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__chan_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:63:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	ctxCh <- r
}

func flow_sortfunc_moved__chan() {rt.P("fixture.go:76:6 flow_sortfunc_moved__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_sortfunc_moved__wg_big() int {rt.P("fixture.go:84:6 flow_sortfunc_moved__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:92:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__wg_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:97:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	*ctxOut = r
	ctxGroup.Done()
}

func flow_sortfunc_moved__wg() {rt.P("fixture.go:111:6 flow_sortfunc_moved__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_big() int {rt.P("fixture.go:122:6 ctrl_1__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:130:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:135:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:148:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_big() int {rt.P("fixture.go:156:6 ctrl_1__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:164:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:169:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:182:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_big() int {rt.P("fixture.go:190:6 ctrl_1__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:198:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:203:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:217:6 ctrl_1__wg")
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
	"flow_sortfunc_moved__go": flow_sortfunc_moved__go,
	"flow_sortfunc_moved__chan": flow_sortfunc_moved__chan,
	"flow_sortfunc_moved__wg": flow_sortfunc_moved__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
