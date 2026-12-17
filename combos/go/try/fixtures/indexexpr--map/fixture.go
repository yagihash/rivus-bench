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
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	panic("ctx")
}

func flow_map_elem__try_rethrow() {rt.P("fixture.go:37:6 flow_map_elem__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:39:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:45:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:46:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	panic("ctx")
}

func flow_map_elem__try_swallow() {rt.P("fixture.go:69:6 flow_map_elem__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:74:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:75:8 func-lit")
		recover()
	}()
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	return 1
}

func flow_map_elem__try_return() {rt.P("fixture.go:96:6 flow_map_elem__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:103:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:104:8 func-lit")
		ctxR++
	}()
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	return 0
}

func flow_map_elem__try_finally() {rt.P("fixture.go:125:6 flow_map_elem__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:132:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:133:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:156:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:158:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:164:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:165:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:188:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:193:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:194:8 func-lit")
		recover()
	}()
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:215:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:222:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:223:8 func-lit")
		ctxR++
	}()
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:244:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:251:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:252:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	m := map[int]string{0: ctxSrc, 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := "c40"
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	panic("ctx")
}

func flow_map_elem_string__try_rethrow() {rt.P("fixture.go:275:6 flow_map_elem_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:277:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:283:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:284:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	m := map[int]string{0: ctxSrc, 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := "c40"
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	panic("ctx")
}

func flow_map_elem_string__try_swallow() {rt.P("fixture.go:307:6 flow_map_elem_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:312:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:313:8 func-lit")
		recover()
	}()
	m := map[int]string{0: ctxSrc, 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := "c40"
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	return 1
}

func flow_map_elem_string__try_return() {rt.P("fixture.go:334:6 flow_map_elem_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:341:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:342:8 func-lit")
		ctxR++
	}()
	m := map[int]string{0: ctxSrc, 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := "c40"
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	return 0
}

func flow_map_elem_string__try_finally() {rt.P("fixture.go:363:6 flow_map_elem_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:370:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:371:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	m := map[int]string{0: "c10", 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:394:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:396:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:402:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:403:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	m := map[int]string{0: "c10", 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:426:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:431:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:432:8 func-lit")
		recover()
	}()
	m := map[int]string{0: "c10", 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:453:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:460:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:461:8 func-lit")
		ctxR++
	}()
	m := map[int]string{0: "c10", 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:482:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_map_elem__try_rethrow": flow_map_elem__try_rethrow,
	"flow_map_elem__try_swallow": flow_map_elem__try_swallow,
	"flow_map_elem__try_return": flow_map_elem__try_return,
	"flow_map_elem__try_finally": flow_map_elem__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_map_elem_string__try_rethrow": flow_map_elem_string__try_rethrow,
	"flow_map_elem_string__try_swallow": flow_map_elem_string__try_swallow,
	"flow_map_elem_string__try_return": flow_map_elem_string__try_return,
	"flow_map_elem_string__try_finally": flow_map_elem_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
