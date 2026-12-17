package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__try_rethrow interface{ get() int }

type flowG_flow_assert_interface__try_rethrow struct{ n int }

func (g flowG_flow_assert_interface__try_rethrow) get() int {rt.P("fixture.go:17:51 flowG_flow_assert_interface__try_rethrow.get")
	return g.n
}

func ctxTryETryRethrow(ctxSrc int) {rt.P("fixture.go:21:6 ctxTryETryRethrow")
	defer func() {rt.P("fixture.go:22:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__try_rethrow{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__try_rethrow)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	panic("ctx")
}

func flow_assert_interface__try_rethrow() {rt.P("fixture.go:40:6 flow_assert_interface__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:42:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

type flowGetter_flow_assert_interface__try_swallow interface{ get() int }

type flowG_flow_assert_interface__try_swallow struct{ n int }

func (g flowG_flow_assert_interface__try_swallow) get() int {rt.P("fixture.go:52:51 flowG_flow_assert_interface__try_swallow.get")
	return g.n
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:56:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:57:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__try_swallow{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__try_swallow)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	panic("ctx")
}

func flow_assert_interface__try_swallow() {rt.P("fixture.go:75:6 flow_assert_interface__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

type flowGetter_flow_assert_interface__try_return interface{ get() int }

type flowG_flow_assert_interface__try_return struct{ n int }

func (g flowG_flow_assert_interface__try_return) get() int {rt.P("fixture.go:84:50 flowG_flow_assert_interface__try_return.get")
	return g.n
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:88:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:89:8 func-lit")
		recover()
	}()
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__try_return{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__try_return)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	return 1
}

func flow_assert_interface__try_return() {rt.P("fixture.go:105:6 flow_assert_interface__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowGetter_flow_assert_interface__try_finally interface{ get() int }

type flowG_flow_assert_interface__try_finally struct{ n int }

func (g flowG_flow_assert_interface__try_finally) get() int {rt.P("fixture.go:116:51 flowG_flow_assert_interface__try_finally.get")
	return g.n
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:120:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:121:8 func-lit")
		ctxR++
	}()
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__try_finally{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__try_finally)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	return 0
}

func flow_assert_interface__try_finally() {rt.P("fixture.go:137:6 flow_assert_interface__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowGetter_ctrl_1__try_rethrow interface{ get() int }

type flowG_ctrl_1__try_rethrow struct{ n int }

func (g flowG_ctrl_1__try_rethrow) get() int {rt.P("fixture.go:148:36 flowG_ctrl_1__try_rethrow.get")
	return g.n
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:152:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:153:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__try_rethrow{n: x}
	s, ok := i.(flowGetter_ctrl_1__try_rethrow)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:171:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:173:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

type flowGetter_ctrl_1__try_swallow interface{ get() int }

type flowG_ctrl_1__try_swallow struct{ n int }

func (g flowG_ctrl_1__try_swallow) get() int {rt.P("fixture.go:183:36 flowG_ctrl_1__try_swallow.get")
	return g.n
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:187:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:188:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__try_swallow{n: x}
	s, ok := i.(flowGetter_ctrl_1__try_swallow)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:206:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

type flowGetter_ctrl_1__try_return interface{ get() int }

type flowG_ctrl_1__try_return struct{ n int }

func (g flowG_ctrl_1__try_return) get() int {rt.P("fixture.go:215:35 flowG_ctrl_1__try_return.get")
	return g.n
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:219:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:220:8 func-lit")
		recover()
	}()
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__try_return{n: x}
	s, ok := i.(flowGetter_ctrl_1__try_return)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:236:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowGetter_ctrl_1__try_finally interface{ get() int }

type flowG_ctrl_1__try_finally struct{ n int }

func (g flowG_ctrl_1__try_finally) get() int {rt.P("fixture.go:247:36 flowG_ctrl_1__try_finally.get")
	return g.n
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:251:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:252:8 func-lit")
		ctxR++
	}()
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__try_finally{n: x}
	s, ok := i.(flowGetter_ctrl_1__try_finally)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:268:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowGetter_flow_assert_interface_string__try_rethrow interface{ get() string }

type flowG_flow_assert_interface_string__try_rethrow struct{ n string }

func (g flowG_flow_assert_interface_string__try_rethrow) get() string {rt.P("fixture.go:279:58 flowG_flow_assert_interface_string__try_rethrow.get")
	return g.n
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:283:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:284:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__try_rethrow{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__try_rethrow)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	panic("ctx")
}

func flow_assert_interface_string__try_rethrow() {rt.P("fixture.go:302:6 flow_assert_interface_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:304:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

type flowGetter_flow_assert_interface_string__try_swallow interface{ get() string }

type flowG_flow_assert_interface_string__try_swallow struct{ n string }

func (g flowG_flow_assert_interface_string__try_swallow) get() string {rt.P("fixture.go:314:58 flowG_flow_assert_interface_string__try_swallow.get")
	return g.n
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:318:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:319:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__try_swallow{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__try_swallow)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	panic("ctx")
}

func flow_assert_interface_string__try_swallow() {rt.P("fixture.go:337:6 flow_assert_interface_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

type flowGetter_flow_assert_interface_string__try_return interface{ get() string }

type flowG_flow_assert_interface_string__try_return struct{ n string }

func (g flowG_flow_assert_interface_string__try_return) get() string {rt.P("fixture.go:346:57 flowG_flow_assert_interface_string__try_return.get")
	return g.n
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:350:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:351:8 func-lit")
		recover()
	}()
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__try_return{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__try_return)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	return 1
}

func flow_assert_interface_string__try_return() {rt.P("fixture.go:367:6 flow_assert_interface_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowGetter_flow_assert_interface_string__try_finally interface{ get() string }

type flowG_flow_assert_interface_string__try_finally struct{ n string }

func (g flowG_flow_assert_interface_string__try_finally) get() string {rt.P("fixture.go:378:58 flowG_flow_assert_interface_string__try_finally.get")
	return g.n
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:382:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:383:8 func-lit")
		ctxR++
	}()
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__try_finally{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__try_finally)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	return 0
}

func flow_assert_interface_string__try_finally() {rt.P("fixture.go:399:6 flow_assert_interface_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowGetter_ctrl_2__try_rethrow interface{ get() string }

type flowG_ctrl_2__try_rethrow struct{ n string }

func (g flowG_ctrl_2__try_rethrow) get() string {rt.P("fixture.go:410:36 flowG_ctrl_2__try_rethrow.get")
	return g.n
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:414:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:415:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__try_rethrow{n: x}
	s, ok := i.(flowGetter_ctrl_2__try_rethrow)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:433:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:435:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

type flowGetter_ctrl_2__try_swallow interface{ get() string }

type flowG_ctrl_2__try_swallow struct{ n string }

func (g flowG_ctrl_2__try_swallow) get() string {rt.P("fixture.go:445:36 flowG_ctrl_2__try_swallow.get")
	return g.n
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:449:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:450:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__try_swallow{n: x}
	s, ok := i.(flowGetter_ctrl_2__try_swallow)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:468:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

type flowGetter_ctrl_2__try_return interface{ get() string }

type flowG_ctrl_2__try_return struct{ n string }

func (g flowG_ctrl_2__try_return) get() string {rt.P("fixture.go:477:35 flowG_ctrl_2__try_return.get")
	return g.n
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:481:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:482:8 func-lit")
		recover()
	}()
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__try_return{n: x}
	s, ok := i.(flowGetter_ctrl_2__try_return)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:498:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowGetter_ctrl_2__try_finally interface{ get() string }

type flowG_ctrl_2__try_finally struct{ n string }

func (g flowG_ctrl_2__try_finally) get() string {rt.P("fixture.go:509:36 flowG_ctrl_2__try_finally.get")
	return g.n
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:513:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:514:8 func-lit")
		ctxR++
	}()
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__try_finally{n: x}
	s, ok := i.(flowGetter_ctrl_2__try_finally)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:530:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_assert_interface__try_rethrow": flow_assert_interface__try_rethrow,
	"flow_assert_interface__try_swallow": flow_assert_interface__try_swallow,
	"flow_assert_interface__try_return": flow_assert_interface__try_return,
	"flow_assert_interface__try_finally": flow_assert_interface__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_assert_interface_string__try_rethrow": flow_assert_interface_string__try_rethrow,
	"flow_assert_interface_string__try_swallow": flow_assert_interface_string__try_swallow,
	"flow_assert_interface_string__try_return": flow_assert_interface_string__try_return,
	"flow_assert_interface_string__try_finally": flow_assert_interface_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
