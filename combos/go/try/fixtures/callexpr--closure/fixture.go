package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxTryETryRethrow(ctxSrc int) {rt.P("fixture.go:13:6 ctxTryETryRethrow")
	defer func() {rt.P("fixture.go:14:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:20:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
	panic("ctx")
}

func flow_closure_capture__try_rethrow() {rt.P("fixture.go:31:6 flow_closure_capture__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:33:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:39:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:40:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:46:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
	panic("ctx")
}

func flow_closure_capture__try_swallow() {rt.P("fixture.go:57:6 flow_closure_capture__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:62:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:63:8 func-lit")
		recover()
	}()
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:67:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
	return 1
}

func flow_closure_capture__try_return() {rt.P("fixture.go:78:6 flow_closure_capture__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:85:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:86:8 func-lit")
		ctxR++
	}()
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:90:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
	return 0
}

func flow_closure_capture__try_finally() {rt.P("fixture.go:101:6 flow_closure_capture__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:108:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:109:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	k := 10
	f := func(n int) int {rt.P("fixture.go:115:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:126:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:128:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:134:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:135:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	k := 10
	f := func(n int) int {rt.P("fixture.go:141:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:152:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:157:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:158:8 func-lit")
		recover()
	}()
	k := 10
	f := func(n int) int {rt.P("fixture.go:162:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:173:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:180:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:181:8 func-lit")
		ctxR++
	}()
	k := 10
	f := func(n int) int {rt.P("fixture.go:185:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:196:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:203:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:204:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	k := ctxSrc
	f := func(n string) string {rt.P("fixture.go:210:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
	panic("ctx")
}

func flow_closure_capture_string__try_rethrow() {rt.P("fixture.go:221:6 flow_closure_capture_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:223:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:229:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:230:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	k := ctxSrc
	f := func(n string) string {rt.P("fixture.go:236:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
	panic("ctx")
}

func flow_closure_capture_string__try_swallow() {rt.P("fixture.go:247:6 flow_closure_capture_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:252:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:253:8 func-lit")
		recover()
	}()
	k := ctxSrc
	f := func(n string) string {rt.P("fixture.go:257:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
	return 1
}

func flow_closure_capture_string__try_return() {rt.P("fixture.go:268:6 flow_closure_capture_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:275:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:276:8 func-lit")
		ctxR++
	}()
	k := ctxSrc
	f := func(n string) string {rt.P("fixture.go:280:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
	return 0
}

func flow_closure_capture_string__try_finally() {rt.P("fixture.go:291:6 flow_closure_capture_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:298:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:299:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	k := "c10"
	f := func(n string) string {rt.P("fixture.go:305:7 func-lit")
		return n + k
	}
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(n)
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:316:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:318:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:324:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:325:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	k := "c10"
	f := func(n string) string {rt.P("fixture.go:331:7 func-lit")
		return n + k
	}
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(n)
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:342:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:347:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:348:8 func-lit")
		recover()
	}()
	k := "c10"
	f := func(n string) string {rt.P("fixture.go:352:7 func-lit")
		return n + k
	}
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(n)
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:363:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:370:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:371:8 func-lit")
		ctxR++
	}()
	k := "c10"
	f := func(n string) string {rt.P("fixture.go:375:7 func-lit")
		return n + k
	}
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(n)
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:386:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_closure_capture__try_rethrow": flow_closure_capture__try_rethrow,
	"flow_closure_capture__try_swallow": flow_closure_capture__try_swallow,
	"flow_closure_capture__try_return": flow_closure_capture__try_return,
	"flow_closure_capture__try_finally": flow_closure_capture__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_closure_capture_string__try_rethrow": flow_closure_capture_string__try_rethrow,
	"flow_closure_capture_string__try_swallow": flow_closure_capture_string__try_swallow,
	"flow_closure_capture_string__try_return": flow_closure_capture_string__try_return,
	"flow_closure_capture_string__try_finally": flow_closure_capture_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
