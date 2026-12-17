package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAccflow_method_receiver__try_rethrow struct{ base int }

func (a flowAccflow_method_receiver__try_rethrow) add(n int) int {rt.P("fixture.go:15:51 flowAccflow_method_receiver__try_rethrow.add")
	return a.base + n
}

func ctxTryETryRethrow(ctxSrc int) {rt.P("fixture.go:19:6 ctxTryETryRethrow")
	defer func() {rt.P("fixture.go:20:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	acc := flowAccflow_method_receiver__try_rethrow{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
	panic("ctx")
}

func flow_method_receiver__try_rethrow() {rt.P("fixture.go:34:6 flow_method_receiver__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:36:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

type flowAccflow_method_receiver__try_swallow struct{ base int }

func (a flowAccflow_method_receiver__try_swallow) add(n int) int {rt.P("fixture.go:44:51 flowAccflow_method_receiver__try_swallow.add")
	return a.base + n
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:48:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:49:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	acc := flowAccflow_method_receiver__try_swallow{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
	panic("ctx")
}

func flow_method_receiver__try_swallow() {rt.P("fixture.go:63:6 flow_method_receiver__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

type flowAccflow_method_receiver__try_return struct{ base int }

func (a flowAccflow_method_receiver__try_return) add(n int) int {rt.P("fixture.go:70:50 flowAccflow_method_receiver__try_return.add")
	return a.base + n
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:74:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:75:8 func-lit")
		recover()
	}()
	acc := flowAccflow_method_receiver__try_return{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
	return 1
}

func flow_method_receiver__try_return() {rt.P("fixture.go:87:6 flow_method_receiver__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAccflow_method_receiver__try_finally struct{ base int }

func (a flowAccflow_method_receiver__try_finally) add(n int) int {rt.P("fixture.go:96:51 flowAccflow_method_receiver__try_finally.add")
	return a.base + n
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:100:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:101:8 func-lit")
		ctxR++
	}()
	acc := flowAccflow_method_receiver__try_finally{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
	return 0
}

func flow_method_receiver__try_finally() {rt.P("fixture.go:113:6 flow_method_receiver__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAccctrl_1__try_rethrow struct{ base int }

func (a flowAccctrl_1__try_rethrow) add(n int) int {rt.P("fixture.go:122:37 flowAccctrl_1__try_rethrow.add")
	return a.base + n
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:126:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:127:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	acc := flowAccctrl_1__try_rethrow{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
	panic("ctx")
}

func ctrl_1__try_rethrow() {rt.P("fixture.go:141:6 ctrl_1__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:143:8 func-lit")
		recover()
	}()
	ctxTryCTryRethrow(ctxS)
}

type flowAccctrl_1__try_swallow struct{ base int }

func (a flowAccctrl_1__try_swallow) add(n int) int {rt.P("fixture.go:151:37 flowAccctrl_1__try_swallow.add")
	return a.base + n
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:155:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:156:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	acc := flowAccctrl_1__try_swallow{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:170:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

type flowAccctrl_1__try_return struct{ base int }

func (a flowAccctrl_1__try_return) add(n int) int {rt.P("fixture.go:177:36 flowAccctrl_1__try_return.add")
	return a.base + n
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:181:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:182:8 func-lit")
		recover()
	}()
	acc := flowAccctrl_1__try_return{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:194:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAccctrl_1__try_finally struct{ base int }

func (a flowAccctrl_1__try_finally) add(n int) int {rt.P("fixture.go:203:37 flowAccctrl_1__try_finally.add")
	return a.base + n
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:207:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:208:8 func-lit")
		ctxR++
	}()
	acc := flowAccctrl_1__try_finally{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:220:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAccflow_method_receiver_string__try_rethrow struct{ base string }

func (a flowAccflow_method_receiver_string__try_rethrow) add(n string) string {rt.P("fixture.go:229:58 flowAccflow_method_receiver_string__try_rethrow.add")
	return a.base + n
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:233:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:234:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	acc := flowAccflow_method_receiver_string__try_rethrow{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
	panic("ctx")
}

func flow_method_receiver_string__try_rethrow() {rt.P("fixture.go:248:6 flow_method_receiver_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:250:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

type flowAccflow_method_receiver_string__try_swallow struct{ base string }

func (a flowAccflow_method_receiver_string__try_swallow) add(n string) string {rt.P("fixture.go:258:58 flowAccflow_method_receiver_string__try_swallow.add")
	return a.base + n
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:262:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:263:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	acc := flowAccflow_method_receiver_string__try_swallow{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
	panic("ctx")
}

func flow_method_receiver_string__try_swallow() {rt.P("fixture.go:277:6 flow_method_receiver_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

type flowAccflow_method_receiver_string__try_return struct{ base string }

func (a flowAccflow_method_receiver_string__try_return) add(n string) string {rt.P("fixture.go:284:57 flowAccflow_method_receiver_string__try_return.add")
	return a.base + n
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:288:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:289:8 func-lit")
		recover()
	}()
	acc := flowAccflow_method_receiver_string__try_return{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
	return 1
}

func flow_method_receiver_string__try_return() {rt.P("fixture.go:301:6 flow_method_receiver_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAccflow_method_receiver_string__try_finally struct{ base string }

func (a flowAccflow_method_receiver_string__try_finally) add(n string) string {rt.P("fixture.go:310:58 flowAccflow_method_receiver_string__try_finally.add")
	return a.base + n
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:314:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:315:8 func-lit")
		ctxR++
	}()
	acc := flowAccflow_method_receiver_string__try_finally{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
	return 0
}

func flow_method_receiver_string__try_finally() {rt.P("fixture.go:327:6 flow_method_receiver_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAccctrl_2__try_rethrow struct{ base string }

func (a flowAccctrl_2__try_rethrow) add(n string) string {rt.P("fixture.go:336:37 flowAccctrl_2__try_rethrow.add")
	return a.base + n
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:340:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:341:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	acc := flowAccctrl_2__try_rethrow{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_rethrow() {rt.P("fixture.go:355:6 ctrl_2__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:357:8 func-lit")
		recover()
	}()
	ctxTrySCTryRethrow(ctxS)
}

type flowAccctrl_2__try_swallow struct{ base string }

func (a flowAccctrl_2__try_swallow) add(n string) string {rt.P("fixture.go:365:37 flowAccctrl_2__try_swallow.add")
	return a.base + n
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:369:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:370:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	acc := flowAccctrl_2__try_swallow{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:384:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

type flowAccctrl_2__try_return struct{ base string }

func (a flowAccctrl_2__try_return) add(n string) string {rt.P("fixture.go:391:36 flowAccctrl_2__try_return.add")
	return a.base + n
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:395:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:396:8 func-lit")
		recover()
	}()
	acc := flowAccctrl_2__try_return{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:408:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAccctrl_2__try_finally struct{ base string }

func (a flowAccctrl_2__try_finally) add(n string) string {rt.P("fixture.go:417:37 flowAccctrl_2__try_finally.add")
	return a.base + n
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:421:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:422:8 func-lit")
		ctxR++
	}()
	acc := flowAccctrl_2__try_finally{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
	return 0
}

func ctrl_2__try_finally() {rt.P("fixture.go:434:6 ctrl_2__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

var flowVariants = map[string]func(){
	"flow_method_receiver__try_rethrow": flow_method_receiver__try_rethrow,
	"flow_method_receiver__try_swallow": flow_method_receiver__try_swallow,
	"flow_method_receiver__try_return": flow_method_receiver__try_return,
	"flow_method_receiver__try_finally": flow_method_receiver__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_method_receiver_string__try_rethrow": flow_method_receiver_string__try_rethrow,
	"flow_method_receiver_string__try_swallow": flow_method_receiver_string__try_swallow,
	"flow_method_receiver_string__try_return": flow_method_receiver_string__try_return,
	"flow_method_receiver_string__try_finally": flow_method_receiver_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
