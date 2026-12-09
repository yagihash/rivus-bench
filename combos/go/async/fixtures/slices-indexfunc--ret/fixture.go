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

func flow_indexfunc_predicate__go_neg(v int) bool {rt.P("fixture.go:16:6 flow_indexfunc_predicate__go_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__go_seven() int {rt.P("fixture.go:23:6 flow_indexfunc_predicate__go_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxGoI(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:31:6 ctxGoI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__go_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:36:27 func-lit")
		return flow_indexfunc_predicate__go_neg(v)
	})
	ctxRes <- i
}

func flow_indexfunc_predicate__go() {rt.P("fixture.go:42:6 flow_indexfunc_predicate__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoI(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_indexfunc_predicate__chan_neg(v int) bool {rt.P("fixture.go:50:6 flow_indexfunc_predicate__chan_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__chan_seven() int {rt.P("fixture.go:57:6 flow_indexfunc_predicate__chan_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxChanI(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:65:6 ctxChanI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__chan_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:70:27 func-lit")
		return flow_indexfunc_predicate__chan_neg(v)
	})
	ctxCh <- i
}

func flow_indexfunc_predicate__chan() {rt.P("fixture.go:76:6 flow_indexfunc_predicate__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanI(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_indexfunc_predicate__wg_neg(v int) bool {rt.P("fixture.go:84:6 flow_indexfunc_predicate__wg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__wg_seven() int {rt.P("fixture.go:91:6 flow_indexfunc_predicate__wg_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxWgI(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:99:6 ctxWgI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__wg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:104:27 func-lit")
		return flow_indexfunc_predicate__wg_neg(v)
	})
	*ctxOut = i
	ctxGroup.Done()
}

func flow_indexfunc_predicate__wg() {rt.P("fixture.go:111:6 flow_indexfunc_predicate__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_neg(v int) bool {rt.P("fixture.go:122:6 ctrl_1__go_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__go_seven() int {rt.P("fixture.go:129:6 ctrl_1__go_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:137:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:142:27 func-lit")
		return ctrl_1__go_neg(v)
	})
	ctxRes <- i
}

func ctrl_1__go() {rt.P("fixture.go:148:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_neg(v int) bool {rt.P("fixture.go:156:6 ctrl_1__chan_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__chan_seven() int {rt.P("fixture.go:163:6 ctrl_1__chan_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:171:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:176:27 func-lit")
		return ctrl_1__chan_neg(v)
	})
	ctxCh <- i
}

func ctrl_1__chan() {rt.P("fixture.go:182:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_neg(v int) bool {rt.P("fixture.go:190:6 ctrl_1__wg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__wg_seven() int {rt.P("fixture.go:197:6 ctrl_1__wg_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:205:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:210:27 func-lit")
		return ctrl_1__wg_neg(v)
	})
	*ctxOut = i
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
	"flow_indexfunc_predicate__go": flow_indexfunc_predicate__go,
	"flow_indexfunc_predicate__chan": flow_indexfunc_predicate__chan,
	"flow_indexfunc_predicate__wg": flow_indexfunc_predicate__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
