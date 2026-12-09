package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowHiflow_builtin_append__go() int {rt.P("fixture.go:15:6 flowHiflow_builtin_append__go")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:26:6 ctxGoE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__go()
	lo := min(top, c)
	ctxRes <- hi + lo
}

func flow_builtin_append__go() {rt.P("fixture.go:41:6 flow_builtin_append__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowHiflow_builtin_append__chan() int {rt.P("fixture.go:49:6 flowHiflow_builtin_append__chan")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:60:6 ctxChanE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__chan()
	lo := min(top, c)
	ctxCh <- hi + lo
}

func flow_builtin_append__chan() {rt.P("fixture.go:75:6 flow_builtin_append__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowHiflow_builtin_append__wg() int {rt.P("fixture.go:83:6 flowHiflow_builtin_append__wg")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:94:6 ctxWgE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__wg()
	lo := min(top, c)
	*ctxOut = hi + lo
	ctxGroup.Done()
}

func flow_builtin_append__wg() {rt.P("fixture.go:110:6 flow_builtin_append__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func flowHictrl_1__go() int {rt.P("fixture.go:121:6 flowHictrl_1__go")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:132:6 ctxGoC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__go()
	lo := min(top, c)
	ctxRes <- hi + lo
}

func ctrl_1__go() {rt.P("fixture.go:147:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flowHictrl_1__chan() int {rt.P("fixture.go:155:6 flowHictrl_1__chan")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:166:6 ctxChanC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__chan()
	lo := min(top, c)
	ctxCh <- hi + lo
}

func ctrl_1__chan() {rt.P("fixture.go:181:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flowHictrl_1__wg() int {rt.P("fixture.go:189:6 flowHictrl_1__wg")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:200:6 ctxWgC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__wg()
	lo := min(top, c)
	*ctxOut = hi + lo
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:216:6 ctrl_1__wg")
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
	"flow_builtin_append__go": flow_builtin_append__go,
	"flow_builtin_append__chan": flow_builtin_append__chan,
	"flow_builtin_append__wg": flow_builtin_append__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
