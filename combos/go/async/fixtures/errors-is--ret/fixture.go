package main

import (
	"errors"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_is_method__go_is struct{ n int }

func (e flow_is_method__go_is) Error() string {rt.P("fixture.go:18:32 flow_is_method__go_is.Error")
	return "is"
}

func (e flow_is_method__go_is) Is(t error) bool {rt.P("fixture.go:22:32 flow_is_method__go_is.Is")
	return flow_is_method__go_odd(e.n)
}

func flow_is_method__go_odd(v any) bool {rt.P("fixture.go:26:6 flow_is_method__go_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxGoI(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:36:6 ctxGoI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__go_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	ctxRes <- r
}

func flow_is_method__go() {rt.P("fixture.go:50:6 flow_is_method__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoI(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flow_is_method__chan_is struct{ n int }

func (e flow_is_method__chan_is) Error() string {rt.P("fixture.go:60:34 flow_is_method__chan_is.Error")
	return "is"
}

func (e flow_is_method__chan_is) Is(t error) bool {rt.P("fixture.go:64:34 flow_is_method__chan_is.Is")
	return flow_is_method__chan_odd(e.n)
}

func flow_is_method__chan_odd(v any) bool {rt.P("fixture.go:68:6 flow_is_method__chan_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxChanI(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:78:6 ctxChanI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__chan_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	ctxCh <- r
}

func flow_is_method__chan() {rt.P("fixture.go:92:6 flow_is_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanI(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_is_method__wg_is struct{ n int }

func (e flow_is_method__wg_is) Error() string {rt.P("fixture.go:102:32 flow_is_method__wg_is.Error")
	return "is"
}

func (e flow_is_method__wg_is) Is(t error) bool {rt.P("fixture.go:106:32 flow_is_method__wg_is.Is")
	return flow_is_method__wg_odd(e.n)
}

func flow_is_method__wg_odd(v any) bool {rt.P("fixture.go:110:6 flow_is_method__wg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxWgI(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:120:6 ctxWgI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__wg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_is_method__wg() {rt.P("fixture.go:135:6 flow_is_method__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type ctrl_1__go_is struct{ n int }

func (e ctrl_1__go_is) Error() string {rt.P("fixture.go:148:24 ctrl_1__go_is.Error")
	return "is"
}

func (e ctrl_1__go_is) Is(t error) bool {rt.P("fixture.go:152:24 ctrl_1__go_is.Is")
	return ctrl_1__go_odd(e.n)
}

func ctrl_1__go_odd(v any) bool {rt.P("fixture.go:156:6 ctrl_1__go_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:166:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__go_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:180:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type ctrl_1__chan_is struct{ n int }

func (e ctrl_1__chan_is) Error() string {rt.P("fixture.go:190:26 ctrl_1__chan_is.Error")
	return "is"
}

func (e ctrl_1__chan_is) Is(t error) bool {rt.P("fixture.go:194:26 ctrl_1__chan_is.Is")
	return ctrl_1__chan_odd(e.n)
}

func ctrl_1__chan_odd(v any) bool {rt.P("fixture.go:198:6 ctrl_1__chan_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:208:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__chan_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:222:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_is struct{ n int }

func (e ctrl_1__wg_is) Error() string {rt.P("fixture.go:232:24 ctrl_1__wg_is.Error")
	return "is"
}

func (e ctrl_1__wg_is) Is(t error) bool {rt.P("fixture.go:236:24 ctrl_1__wg_is.Is")
	return ctrl_1__wg_odd(e.n)
}

func ctrl_1__wg_odd(v any) bool {rt.P("fixture.go:240:6 ctrl_1__wg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:250:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__wg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:265:6 ctrl_1__wg")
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
	"flow_is_method__go": flow_is_method__go,
	"flow_is_method__chan": flow_is_method__chan,
	"flow_is_method__wg": flow_is_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
