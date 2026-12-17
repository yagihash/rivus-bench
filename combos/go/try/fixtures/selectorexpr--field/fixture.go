package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_keep__try_rethrow struct{ x, y int }

func ctxTryETryRethrow(ctxSrc int) {rt.P("fixture.go:15:6 ctxTryETryRethrow")
	defer func() {rt.P("fixture.go:16:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	s := flowPt_flow_field_keep__try_rethrow{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	panic("ctx")
}

func flow_field_keep__try_rethrow() {rt.P("fixture.go:33:6 flow_field_keep__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:35:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

type flowPt_flow_field_keep__try_swallow struct{ x, y int }

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:43:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:44:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	s := flowPt_flow_field_keep__try_swallow{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	panic("ctx")
}

func flow_field_keep__try_swallow() {rt.P("fixture.go:61:6 flow_field_keep__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

type flowPt_flow_field_keep__try_return struct{ x, y int }

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:68:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:69:8 func-lit")
		recover()
	}()
	s := flowPt_flow_field_keep__try_return{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	return 1
}

func flow_field_keep__try_return() {rt.P("fixture.go:84:6 flow_field_keep__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowPt_flow_field_keep__try_finally struct{ x, y int }

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:93:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:94:8 func-lit")
		ctxR++
	}()
	s := flowPt_flow_field_keep__try_finally{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	return 0
}

func flow_field_keep__try_finally() {rt.P("fixture.go:109:6 flow_field_keep__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowPt_ctrl_1__try_rethrow struct{ x, y int }

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:118:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:119:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	s := flowPt_ctrl_1__try_rethrow{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:136:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:138:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

type flowPt_ctrl_1__try_swallow struct{ x, y int }

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:146:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:147:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	s := flowPt_ctrl_1__try_swallow{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:164:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

type flowPt_ctrl_1__try_return struct{ x, y int }

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:171:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:172:8 func-lit")
		recover()
	}()
	s := flowPt_ctrl_1__try_return{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:187:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowPt_ctrl_1__try_finally struct{ x, y int }

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:196:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:197:8 func-lit")
		ctxR++
	}()
	s := flowPt_ctrl_1__try_finally{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:212:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowPt_flow_field_keep_string__try_rethrow struct{ x, y string }

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:221:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:222:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	s := flowPt_flow_field_keep_string__try_rethrow{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	panic("ctx")
}

func flow_field_keep_string__try_rethrow() {rt.P("fixture.go:239:6 flow_field_keep_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:241:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

type flowPt_flow_field_keep_string__try_swallow struct{ x, y string }

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:249:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:250:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	s := flowPt_flow_field_keep_string__try_swallow{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	panic("ctx")
}

func flow_field_keep_string__try_swallow() {rt.P("fixture.go:267:6 flow_field_keep_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

type flowPt_flow_field_keep_string__try_return struct{ x, y string }

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:274:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:275:8 func-lit")
		recover()
	}()
	s := flowPt_flow_field_keep_string__try_return{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	return 1
}

func flow_field_keep_string__try_return() {rt.P("fixture.go:290:6 flow_field_keep_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowPt_flow_field_keep_string__try_finally struct{ x, y string }

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:299:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:300:8 func-lit")
		ctxR++
	}()
	s := flowPt_flow_field_keep_string__try_finally{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	return 0
}

func flow_field_keep_string__try_finally() {rt.P("fixture.go:315:6 flow_field_keep_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowPt_ctrl_2__try_rethrow struct{ x, y string }

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:324:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:325:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	s := flowPt_ctrl_2__try_rethrow{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:342:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:344:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

type flowPt_ctrl_2__try_swallow struct{ x, y string }

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:352:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:353:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	s := flowPt_ctrl_2__try_swallow{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:370:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

type flowPt_ctrl_2__try_return struct{ x, y string }

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:377:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:378:8 func-lit")
		recover()
	}()
	s := flowPt_ctrl_2__try_return{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:393:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowPt_ctrl_2__try_finally struct{ x, y string }

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:402:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:403:8 func-lit")
		ctxR++
	}()
	s := flowPt_ctrl_2__try_finally{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:418:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_field_keep__try_rethrow": flow_field_keep__try_rethrow,
	"flow_field_keep__try_swallow": flow_field_keep__try_swallow,
	"flow_field_keep__try_return": flow_field_keep__try_return,
	"flow_field_keep__try_finally": flow_field_keep__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_field_keep_string__try_rethrow": flow_field_keep_string__try_rethrow,
	"flow_field_keep_string__try_swallow": flow_field_keep_string__try_swallow,
	"flow_field_keep_string__try_return": flow_field_keep_string__try_return,
	"flow_field_keep_string__try_finally": flow_field_keep_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
