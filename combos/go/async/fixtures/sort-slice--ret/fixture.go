package main

import (
	"sort"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_moved__go_big() int {rt.P("fixture.go:16:6 flow_slice_moved__go_big")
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
	s := []int{flow_slice_moved__go_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:29:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	ctxRes <- r
}

func flow_slice_moved__go() {rt.P("fixture.go:36:6 flow_slice_moved__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_slice_moved__chan_big() int {rt.P("fixture.go:44:6 flow_slice_moved__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:52:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__chan_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:57:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	ctxCh <- r
}

func flow_slice_moved__chan() {rt.P("fixture.go:64:6 flow_slice_moved__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_slice_moved__wg_big() int {rt.P("fixture.go:72:6 flow_slice_moved__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:80:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__wg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:85:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	*ctxOut = r
	ctxGroup.Done()
}

func flow_slice_moved__wg() {rt.P("fixture.go:93:6 flow_slice_moved__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_big() int {rt.P("fixture.go:104:6 ctrl_1__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:112:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:117:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:124:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_big() int {rt.P("fixture.go:132:6 ctrl_1__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:140:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:145:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:152:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_big() int {rt.P("fixture.go:160:6 ctrl_1__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:168:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:173:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:181:6 ctrl_1__wg")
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
	"flow_slice_moved__go": flow_slice_moved__go,
	"flow_slice_moved__chan": flow_slice_moved__chan,
	"flow_slice_moved__wg": flow_slice_moved__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
