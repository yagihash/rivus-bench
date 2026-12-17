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
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
	panic("ctx")
}

func flow_left__try_rethrow() {rt.P("fixture.go:28:6 flow_left__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:30:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:36:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:37:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
	panic("ctx")
}

func flow_left__try_swallow() {rt.P("fixture.go:51:6 flow_left__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:56:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:57:8 func-lit")
		recover()
	}()
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
	return 1
}

func flow_left__try_return() {rt.P("fixture.go:69:6 flow_left__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:76:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:77:8 func-lit")
		ctxR++
	}()
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
	return 0
}

func flow_left__try_finally() {rt.P("fixture.go:89:6 flow_left__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:96:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:97:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:111:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:113:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:119:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:120:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:134:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:139:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:140:8 func-lit")
		recover()
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:152:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:159:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:160:8 func-lit")
		ctxR++
	}()
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:172:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:179:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:180:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
	panic("ctx")
}

func flow_left_string__try_rethrow() {rt.P("fixture.go:194:6 flow_left_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:196:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:202:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:203:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
	panic("ctx")
}

func flow_left_string__try_swallow() {rt.P("fixture.go:217:6 flow_left_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:222:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:223:8 func-lit")
		recover()
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
	return 1
}

func flow_left_string__try_return() {rt.P("fixture.go:235:6 flow_left_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:242:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:243:8 func-lit")
		ctxR++
	}()
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
	return 0
}

func flow_left_string__try_finally() {rt.P("fixture.go:255:6 flow_left_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:262:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:263:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:277:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:279:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:285:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:286:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:300:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:305:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:306:8 func-lit")
		recover()
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:318:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:325:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:326:8 func-lit")
		ctxR++
	}()
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:338:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_left__try_rethrow": flow_left__try_rethrow,
	"flow_left__try_swallow": flow_left__try_swallow,
	"flow_left__try_return": flow_left__try_return,
	"flow_left__try_finally": flow_left__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_left_string__try_rethrow": flow_left_string__try_rethrow,
	"flow_left_string__try_swallow": flow_left_string__try_swallow,
	"flow_left_string__try_return": flow_left_string__try_return,
	"flow_left_string__try_finally": flow_left_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
