package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_value_first__try_rethrow(a, b int) int {rt.P("fixture.go:13:6 flowPickflow_value_first__try_rethrow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryETryRethrow(ctxSrc int) {rt.P("fixture.go:20:6 ctxTryETryRethrow")
	defer func() {rt.P("fixture.go:21:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	f := flowPickflow_value_first__try_rethrow
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
	panic("ctx")
}

func flow_value_first__try_rethrow() {rt.P("fixture.go:36:6 flow_value_first__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:38:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

func flowPickflow_value_first__try_swallow(a, b int) int {rt.P("fixture.go:44:6 flowPickflow_value_first__try_swallow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:51:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:52:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	f := flowPickflow_value_first__try_swallow
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
	panic("ctx")
}

func flow_value_first__try_swallow() {rt.P("fixture.go:67:6 flow_value_first__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

func flowPickflow_value_first__try_return(a, b int) int {rt.P("fixture.go:72:6 flowPickflow_value_first__try_return")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:79:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:80:8 func-lit")
		recover()
	}()
	f := flowPickflow_value_first__try_return
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
	return 1
}

func flow_value_first__try_return() {rt.P("fixture.go:93:6 flow_value_first__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func flowPickflow_value_first__try_finally(a, b int) int {rt.P("fixture.go:100:6 flowPickflow_value_first__try_finally")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:107:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:108:8 func-lit")
		ctxR++
	}()
	f := flowPickflow_value_first__try_finally
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
	return 0
}

func flow_value_first__try_finally() {rt.P("fixture.go:121:6 flow_value_first__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func flowPickctrl_1__try_rethrow(a, b int) int {rt.P("fixture.go:128:6 flowPickctrl_1__try_rethrow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:135:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:136:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	f := flowPickctrl_1__try_rethrow
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:151:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:153:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

func flowPickctrl_1__try_swallow(a, b int) int {rt.P("fixture.go:159:6 flowPickctrl_1__try_swallow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:166:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:167:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	f := flowPickctrl_1__try_swallow
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:182:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

func flowPickctrl_1__try_return(a, b int) int {rt.P("fixture.go:187:6 flowPickctrl_1__try_return")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:194:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:195:8 func-lit")
		recover()
	}()
	f := flowPickctrl_1__try_return
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:208:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func flowPickctrl_1__try_finally(a, b int) int {rt.P("fixture.go:215:6 flowPickctrl_1__try_finally")
	if rt.D() {
		return b
	}
	return a
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:222:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:223:8 func-lit")
		ctxR++
	}()
	f := flowPickctrl_1__try_finally
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:236:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func flowPickflow_value_first_string__try_rethrow(a, b string) string {rt.P("fixture.go:243:6 flowPickflow_value_first_string__try_rethrow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:250:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:251:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	f := flowPickflow_value_first_string__try_rethrow
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
	panic("ctx")
}

func flow_value_first_string__try_rethrow() {rt.P("fixture.go:266:6 flow_value_first_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:268:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

func flowPickflow_value_first_string__try_swallow(a, b string) string {rt.P("fixture.go:274:6 flowPickflow_value_first_string__try_swallow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:281:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:282:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	f := flowPickflow_value_first_string__try_swallow
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
	panic("ctx")
}

func flow_value_first_string__try_swallow() {rt.P("fixture.go:297:6 flow_value_first_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

func flowPickflow_value_first_string__try_return(a, b string) string {rt.P("fixture.go:302:6 flowPickflow_value_first_string__try_return")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:309:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:310:8 func-lit")
		recover()
	}()
	f := flowPickflow_value_first_string__try_return
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
	return 1
}

func flow_value_first_string__try_return() {rt.P("fixture.go:323:6 flow_value_first_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func flowPickflow_value_first_string__try_finally(a, b string) string {rt.P("fixture.go:330:6 flowPickflow_value_first_string__try_finally")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:337:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:338:8 func-lit")
		ctxR++
	}()
	f := flowPickflow_value_first_string__try_finally
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
	return 0
}

func flow_value_first_string__try_finally() {rt.P("fixture.go:351:6 flow_value_first_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func flowPickctrl_2__try_rethrow(a, b string) string {rt.P("fixture.go:358:6 flowPickctrl_2__try_rethrow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:365:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:366:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	f := flowPickctrl_2__try_rethrow
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:381:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:383:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

func flowPickctrl_2__try_swallow(a, b string) string {rt.P("fixture.go:389:6 flowPickctrl_2__try_swallow")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:396:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:397:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	f := flowPickctrl_2__try_swallow
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:412:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

func flowPickctrl_2__try_return(a, b string) string {rt.P("fixture.go:417:6 flowPickctrl_2__try_return")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:424:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:425:8 func-lit")
		recover()
	}()
	f := flowPickctrl_2__try_return
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:438:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func flowPickctrl_2__try_finally(a, b string) string {rt.P("fixture.go:445:6 flowPickctrl_2__try_finally")
	if rt.D() {
		return b
	}
	return a
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:452:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:453:8 func-lit")
		ctxR++
	}()
	f := flowPickctrl_2__try_finally
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:466:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_value_first__try_rethrow": flow_value_first__try_rethrow,
	"flow_value_first__try_swallow": flow_value_first__try_swallow,
	"flow_value_first__try_return": flow_value_first__try_return,
	"flow_value_first__try_finally": flow_value_first__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_value_first_string__try_rethrow": flow_value_first_string__try_rethrow,
	"flow_value_first_string__try_swallow": flow_value_first_string__try_swallow,
	"flow_value_first_string__try_return": flow_value_first_string__try_return,
	"flow_value_first_string__try_finally": flow_value_first_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
