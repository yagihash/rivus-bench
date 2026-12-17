package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first__try_rethrow_get interface{ get() int }

type flow_dynamic_first__try_rethrow_x struct{ n int }

func (x flow_dynamic_first__try_rethrow_x) get() int {rt.P("fixture.go:17:44 flow_dynamic_first__try_rethrow_x.get")
	return x.n
}

type flow_dynamic_first__try_rethrow_y struct{ n int }

func (y flow_dynamic_first__try_rethrow_y) get() int {rt.P("fixture.go:23:44 flow_dynamic_first__try_rethrow_y.get")
	return y.n + -5
}

func ctxTryETryRethrow(ctxSrc int) {rt.P("fixture.go:27:6 ctxTryETryRethrow")
	defer func() {rt.P("fixture.go:28:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__try_rethrow_get = flow_dynamic_first__try_rethrow_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__try_rethrow_y{n: y}
	}
	r := i.get()
	sink(r)
	panic("ctx")
}

func flow_dynamic_first__try_rethrow() {rt.P("fixture.go:46:6 flow_dynamic_first__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:48:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

type flow_dynamic_first__try_swallow_get interface{ get() int }

type flow_dynamic_first__try_swallow_x struct{ n int }

func (x flow_dynamic_first__try_swallow_x) get() int {rt.P("fixture.go:58:44 flow_dynamic_first__try_swallow_x.get")
	return x.n
}

type flow_dynamic_first__try_swallow_y struct{ n int }

func (y flow_dynamic_first__try_swallow_y) get() int {rt.P("fixture.go:64:44 flow_dynamic_first__try_swallow_y.get")
	return y.n + -5
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:68:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:69:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__try_swallow_get = flow_dynamic_first__try_swallow_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__try_swallow_y{n: y}
	}
	r := i.get()
	sink(r)
	panic("ctx")
}

func flow_dynamic_first__try_swallow() {rt.P("fixture.go:87:6 flow_dynamic_first__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

type flow_dynamic_first__try_return_get interface{ get() int }

type flow_dynamic_first__try_return_x struct{ n int }

func (x flow_dynamic_first__try_return_x) get() int {rt.P("fixture.go:96:43 flow_dynamic_first__try_return_x.get")
	return x.n
}

type flow_dynamic_first__try_return_y struct{ n int }

func (y flow_dynamic_first__try_return_y) get() int {rt.P("fixture.go:102:43 flow_dynamic_first__try_return_y.get")
	return y.n + -5
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:106:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:107:8 func-lit")
		recover()
	}()
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__try_return_get = flow_dynamic_first__try_return_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__try_return_y{n: y}
	}
	r := i.get()
	sink(r)
	return 1
}

func flow_dynamic_first__try_return() {rt.P("fixture.go:123:6 flow_dynamic_first__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flow_dynamic_first__try_finally_get interface{ get() int }

type flow_dynamic_first__try_finally_x struct{ n int }

func (x flow_dynamic_first__try_finally_x) get() int {rt.P("fixture.go:134:44 flow_dynamic_first__try_finally_x.get")
	return x.n
}

type flow_dynamic_first__try_finally_y struct{ n int }

func (y flow_dynamic_first__try_finally_y) get() int {rt.P("fixture.go:140:44 flow_dynamic_first__try_finally_y.get")
	return y.n + -5
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:144:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:145:8 func-lit")
		ctxR++
	}()
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__try_finally_get = flow_dynamic_first__try_finally_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__try_finally_y{n: y}
	}
	r := i.get()
	sink(r)
	return 0
}

func flow_dynamic_first__try_finally() {rt.P("fixture.go:161:6 flow_dynamic_first__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type ctrl_1__try_rethrow_get interface{ get() int }

type ctrl_1__try_rethrow_x struct{ n int }

func (x ctrl_1__try_rethrow_x) get() int {rt.P("fixture.go:172:32 ctrl_1__try_rethrow_x.get")
	return x.n
}

type ctrl_1__try_rethrow_y struct{ n int }

func (y ctrl_1__try_rethrow_y) get() int {rt.P("fixture.go:178:32 ctrl_1__try_rethrow_y.get")
	return y.n + -5
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:182:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:183:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__try_rethrow_get = ctrl_1__try_rethrow_x{n: x}
	if rt.D() {
		i = ctrl_1__try_rethrow_y{n: y}
	}
	r := i.get()
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:201:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:203:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

type ctrl_1__try_swallow_get interface{ get() int }

type ctrl_1__try_swallow_x struct{ n int }

func (x ctrl_1__try_swallow_x) get() int {rt.P("fixture.go:213:32 ctrl_1__try_swallow_x.get")
	return x.n
}

type ctrl_1__try_swallow_y struct{ n int }

func (y ctrl_1__try_swallow_y) get() int {rt.P("fixture.go:219:32 ctrl_1__try_swallow_y.get")
	return y.n + -5
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:223:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:224:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__try_swallow_get = ctrl_1__try_swallow_x{n: x}
	if rt.D() {
		i = ctrl_1__try_swallow_y{n: y}
	}
	r := i.get()
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:242:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

type ctrl_1__try_return_get interface{ get() int }

type ctrl_1__try_return_x struct{ n int }

func (x ctrl_1__try_return_x) get() int {rt.P("fixture.go:251:31 ctrl_1__try_return_x.get")
	return x.n
}

type ctrl_1__try_return_y struct{ n int }

func (y ctrl_1__try_return_y) get() int {rt.P("fixture.go:257:31 ctrl_1__try_return_y.get")
	return y.n + -5
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:261:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:262:8 func-lit")
		recover()
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__try_return_get = ctrl_1__try_return_x{n: x}
	if rt.D() {
		i = ctrl_1__try_return_y{n: y}
	}
	r := i.get()
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:278:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type ctrl_1__try_finally_get interface{ get() int }

type ctrl_1__try_finally_x struct{ n int }

func (x ctrl_1__try_finally_x) get() int {rt.P("fixture.go:289:32 ctrl_1__try_finally_x.get")
	return x.n
}

type ctrl_1__try_finally_y struct{ n int }

func (y ctrl_1__try_finally_y) get() int {rt.P("fixture.go:295:32 ctrl_1__try_finally_y.get")
	return y.n + -5
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:299:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:300:8 func-lit")
		ctxR++
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__try_finally_get = ctrl_1__try_finally_x{n: x}
	if rt.D() {
		i = ctrl_1__try_finally_y{n: y}
	}
	r := i.get()
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:316:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flow_dynamic_first_string__try_rethrow_get interface{ get() string }

type flow_dynamic_first_string__try_rethrow_x struct{ n string }

func (x flow_dynamic_first_string__try_rethrow_x) get() string {rt.P("fixture.go:327:51 flow_dynamic_first_string__try_rethrow_x.get")
	return x.n
}

type flow_dynamic_first_string__try_rethrow_y struct{ n string }

func (y flow_dynamic_first_string__try_rethrow_y) get() string {rt.P("fixture.go:333:51 flow_dynamic_first_string__try_rethrow_y.get")
	return y.n + "mark"
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:337:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:338:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__try_rethrow_get = flow_dynamic_first_string__try_rethrow_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__try_rethrow_y{n: y}
	}
	r := i.get()
	sinkString(r)
	panic("ctx")
}

func flow_dynamic_first_string__try_rethrow() {rt.P("fixture.go:356:6 flow_dynamic_first_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:358:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

type flow_dynamic_first_string__try_swallow_get interface{ get() string }

type flow_dynamic_first_string__try_swallow_x struct{ n string }

func (x flow_dynamic_first_string__try_swallow_x) get() string {rt.P("fixture.go:368:51 flow_dynamic_first_string__try_swallow_x.get")
	return x.n
}

type flow_dynamic_first_string__try_swallow_y struct{ n string }

func (y flow_dynamic_first_string__try_swallow_y) get() string {rt.P("fixture.go:374:51 flow_dynamic_first_string__try_swallow_y.get")
	return y.n + "mark"
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:378:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:379:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__try_swallow_get = flow_dynamic_first_string__try_swallow_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__try_swallow_y{n: y}
	}
	r := i.get()
	sinkString(r)
	panic("ctx")
}

func flow_dynamic_first_string__try_swallow() {rt.P("fixture.go:397:6 flow_dynamic_first_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

type flow_dynamic_first_string__try_return_get interface{ get() string }

type flow_dynamic_first_string__try_return_x struct{ n string }

func (x flow_dynamic_first_string__try_return_x) get() string {rt.P("fixture.go:406:50 flow_dynamic_first_string__try_return_x.get")
	return x.n
}

type flow_dynamic_first_string__try_return_y struct{ n string }

func (y flow_dynamic_first_string__try_return_y) get() string {rt.P("fixture.go:412:50 flow_dynamic_first_string__try_return_y.get")
	return y.n + "mark"
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:416:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:417:8 func-lit")
		recover()
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__try_return_get = flow_dynamic_first_string__try_return_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__try_return_y{n: y}
	}
	r := i.get()
	sinkString(r)
	return 1
}

func flow_dynamic_first_string__try_return() {rt.P("fixture.go:433:6 flow_dynamic_first_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flow_dynamic_first_string__try_finally_get interface{ get() string }

type flow_dynamic_first_string__try_finally_x struct{ n string }

func (x flow_dynamic_first_string__try_finally_x) get() string {rt.P("fixture.go:444:51 flow_dynamic_first_string__try_finally_x.get")
	return x.n
}

type flow_dynamic_first_string__try_finally_y struct{ n string }

func (y flow_dynamic_first_string__try_finally_y) get() string {rt.P("fixture.go:450:51 flow_dynamic_first_string__try_finally_y.get")
	return y.n + "mark"
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:454:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:455:8 func-lit")
		ctxR++
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__try_finally_get = flow_dynamic_first_string__try_finally_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__try_finally_y{n: y}
	}
	r := i.get()
	sinkString(r)
	return 0
}

func flow_dynamic_first_string__try_finally() {rt.P("fixture.go:471:6 flow_dynamic_first_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type ctrl_2__try_rethrow_get interface{ get() string }

type ctrl_2__try_rethrow_x struct{ n string }

func (x ctrl_2__try_rethrow_x) get() string {rt.P("fixture.go:482:32 ctrl_2__try_rethrow_x.get")
	return x.n
}

type ctrl_2__try_rethrow_y struct{ n string }

func (y ctrl_2__try_rethrow_y) get() string {rt.P("fixture.go:488:32 ctrl_2__try_rethrow_y.get")
	return y.n + "mark"
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:492:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:493:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__try_rethrow_get = ctrl_2__try_rethrow_x{n: x}
	if rt.D() {
		i = ctrl_2__try_rethrow_y{n: y}
	}
	r := i.get()
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:511:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:513:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

type ctrl_2__try_swallow_get interface{ get() string }

type ctrl_2__try_swallow_x struct{ n string }

func (x ctrl_2__try_swallow_x) get() string {rt.P("fixture.go:523:32 ctrl_2__try_swallow_x.get")
	return x.n
}

type ctrl_2__try_swallow_y struct{ n string }

func (y ctrl_2__try_swallow_y) get() string {rt.P("fixture.go:529:32 ctrl_2__try_swallow_y.get")
	return y.n + "mark"
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:533:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:534:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__try_swallow_get = ctrl_2__try_swallow_x{n: x}
	if rt.D() {
		i = ctrl_2__try_swallow_y{n: y}
	}
	r := i.get()
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:552:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

type ctrl_2__try_return_get interface{ get() string }

type ctrl_2__try_return_x struct{ n string }

func (x ctrl_2__try_return_x) get() string {rt.P("fixture.go:561:31 ctrl_2__try_return_x.get")
	return x.n
}

type ctrl_2__try_return_y struct{ n string }

func (y ctrl_2__try_return_y) get() string {rt.P("fixture.go:567:31 ctrl_2__try_return_y.get")
	return y.n + "mark"
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:571:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:572:8 func-lit")
		recover()
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__try_return_get = ctrl_2__try_return_x{n: x}
	if rt.D() {
		i = ctrl_2__try_return_y{n: y}
	}
	r := i.get()
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:588:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type ctrl_2__try_finally_get interface{ get() string }

type ctrl_2__try_finally_x struct{ n string }

func (x ctrl_2__try_finally_x) get() string {rt.P("fixture.go:599:32 ctrl_2__try_finally_x.get")
	return x.n
}

type ctrl_2__try_finally_y struct{ n string }

func (y ctrl_2__try_finally_y) get() string {rt.P("fixture.go:605:32 ctrl_2__try_finally_y.get")
	return y.n + "mark"
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:609:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:610:8 func-lit")
		ctxR++
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__try_finally_get = ctrl_2__try_finally_x{n: x}
	if rt.D() {
		i = ctrl_2__try_finally_y{n: y}
	}
	r := i.get()
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:626:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_dynamic_first__try_rethrow": flow_dynamic_first__try_rethrow,
	"flow_dynamic_first__try_swallow": flow_dynamic_first__try_swallow,
	"flow_dynamic_first__try_return": flow_dynamic_first__try_return,
	"flow_dynamic_first__try_finally": flow_dynamic_first__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_dynamic_first_string__try_rethrow": flow_dynamic_first_string__try_rethrow,
	"flow_dynamic_first_string__try_swallow": flow_dynamic_first_string__try_swallow,
	"flow_dynamic_first_string__try_return": flow_dynamic_first_string__try_return,
	"flow_dynamic_first_string__try_finally": flow_dynamic_first_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
