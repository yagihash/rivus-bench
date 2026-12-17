package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__try_rethrow interface{ add(n int) int }

type flowImplflow_iface_receiver__try_rethrow struct{ base int }

func (a flowImplflow_iface_receiver__try_rethrow) add(n int) int {rt.P("fixture.go:17:51 flowImplflow_iface_receiver__try_rethrow.add")
	return a.base + n
}

func ctxTryETryRethrow(ctxSrc int) {rt.P("fixture.go:21:6 ctxTryETryRethrow")
	defer func() {rt.P("fixture.go:22:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	var s flowAdderflow_iface_receiver__try_rethrow = flowImplflow_iface_receiver__try_rethrow{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
	panic("ctx")
}

func flow_iface_receiver__try_rethrow() {rt.P("fixture.go:36:6 flow_iface_receiver__try_rethrow")
	ctxS := source()
	defer func() {rt.P("fixture.go:38:8 func-lit")
		recover()
	}()
	ctxTryETryRethrow(ctxS)
}

type flowAdderflow_iface_receiver__try_swallow interface{ add(n int) int }

type flowImplflow_iface_receiver__try_swallow struct{ base int }

func (a flowImplflow_iface_receiver__try_swallow) add(n int) int {rt.P("fixture.go:48:51 flowImplflow_iface_receiver__try_swallow.add")
	return a.base + n
}

func ctxTryETrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:52:6 ctxTryETrySwallow")
	defer func() {rt.P("fixture.go:53:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	var s flowAdderflow_iface_receiver__try_swallow = flowImplflow_iface_receiver__try_swallow{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
	panic("ctx")
}

func flow_iface_receiver__try_swallow() {rt.P("fixture.go:67:6 flow_iface_receiver__try_swallow")
	ctxS := source()
	ctxTryETrySwallow(ctxS)
}

type flowAdderflow_iface_receiver__try_return interface{ add(n int) int }

type flowImplflow_iface_receiver__try_return struct{ base int }

func (a flowImplflow_iface_receiver__try_return) add(n int) int {rt.P("fixture.go:76:50 flowImplflow_iface_receiver__try_return.add")
	return a.base + n
}

func ctxTryETryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:80:6 ctxTryETryReturn")
	defer func() {rt.P("fixture.go:81:8 func-lit")
		recover()
	}()
	var s flowAdderflow_iface_receiver__try_return = flowImplflow_iface_receiver__try_return{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
	return 1
}

func flow_iface_receiver__try_return() {rt.P("fixture.go:93:6 flow_iface_receiver__try_return")
	ctxS := source()
	ctxV := ctxTryETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAdderflow_iface_receiver__try_finally interface{ add(n int) int }

type flowImplflow_iface_receiver__try_finally struct{ base int }

func (a flowImplflow_iface_receiver__try_finally) add(n int) int {rt.P("fixture.go:104:51 flowImplflow_iface_receiver__try_finally.add")
	return a.base + n
}

func ctxTryETryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:108:6 ctxTryETryFinally")
	defer func() {rt.P("fixture.go:109:8 func-lit")
		ctxR++
	}()
	var s flowAdderflow_iface_receiver__try_finally = flowImplflow_iface_receiver__try_finally{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
	return 0
}

func flow_iface_receiver__try_finally() {rt.P("fixture.go:121:6 flow_iface_receiver__try_finally")
	ctxS := source()
	ctxV := ctxTryETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAdderctrl_1__try_rethrow interface{ add(n int) int }

type flowImplctrl_1__try_rethrow struct{ base int }

func (a flowImplctrl_1__try_rethrow) add(n int) int {rt.P("fixture.go:132:38 flowImplctrl_1__try_rethrow.add")
	return a.base + n
}

func ctxTryCTryRethrow(ctxSrc int) {rt.P("fixture.go:136:6 ctxTryCTryRethrow")
	defer func() {rt.P("fixture.go:137:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	var s flowAdderctrl_1__try_rethrow = flowImplctrl_1__try_rethrow{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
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

type flowAdderctrl_1__try_swallow interface{ add(n int) int }

type flowImplctrl_1__try_swallow struct{ base int }

func (a flowImplctrl_1__try_swallow) add(n int) int {rt.P("fixture.go:163:38 flowImplctrl_1__try_swallow.add")
	return a.base + n
}

func ctxTryCTrySwallow(ctxSrc int) (ctxR int) {rt.P("fixture.go:167:6 ctxTryCTrySwallow")
	defer func() {rt.P("fixture.go:168:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	var s flowAdderctrl_1__try_swallow = flowImplctrl_1__try_swallow{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
	panic("ctx")
}

func ctrl_1__try_swallow() {rt.P("fixture.go:182:6 ctrl_1__try_swallow")
	ctxS := source()
	ctxTryCTrySwallow(ctxS)
}

type flowAdderctrl_1__try_return interface{ add(n int) int }

type flowImplctrl_1__try_return struct{ base int }

func (a flowImplctrl_1__try_return) add(n int) int {rt.P("fixture.go:191:37 flowImplctrl_1__try_return.add")
	return a.base + n
}

func ctxTryCTryReturn(ctxSrc int) (ctxR int) {rt.P("fixture.go:195:6 ctxTryCTryReturn")
	defer func() {rt.P("fixture.go:196:8 func-lit")
		recover()
	}()
	var s flowAdderctrl_1__try_return = flowImplctrl_1__try_return{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
	return 1
}

func ctrl_1__try_return() {rt.P("fixture.go:208:6 ctrl_1__try_return")
	ctxS := source()
	ctxV := ctxTryCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAdderctrl_1__try_finally interface{ add(n int) int }

type flowImplctrl_1__try_finally struct{ base int }

func (a flowImplctrl_1__try_finally) add(n int) int {rt.P("fixture.go:219:38 flowImplctrl_1__try_finally.add")
	return a.base + n
}

func ctxTryCTryFinally(ctxSrc int) (ctxR int) {rt.P("fixture.go:223:6 ctxTryCTryFinally")
	defer func() {rt.P("fixture.go:224:8 func-lit")
		ctxR++
	}()
	var s flowAdderctrl_1__try_finally = flowImplctrl_1__try_finally{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
	return 0
}

func ctrl_1__try_finally() {rt.P("fixture.go:236:6 ctrl_1__try_finally")
	ctxS := source()
	ctxV := ctxTryCTryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAdderflow_iface_receiver_string__try_rethrow interface{ add(n string) string }

type flowImplflow_iface_receiver_string__try_rethrow struct{ base string }

func (a flowImplflow_iface_receiver_string__try_rethrow) add(n string) string {rt.P("fixture.go:247:58 flowImplflow_iface_receiver_string__try_rethrow.add")
	return a.base + n
}

func ctxTrySETryRethrow(ctxSrc string) {rt.P("fixture.go:251:6 ctxTrySETryRethrow")
	defer func() {rt.P("fixture.go:252:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	var s flowAdderflow_iface_receiver_string__try_rethrow = flowImplflow_iface_receiver_string__try_rethrow{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
	panic("ctx")
}

func flow_iface_receiver_string__try_rethrow() {rt.P("fixture.go:266:6 flow_iface_receiver_string__try_rethrow")
	ctxS := sourceString()
	defer func() {rt.P("fixture.go:268:8 func-lit")
		recover()
	}()
	ctxTrySETryRethrow(ctxS)
}

type flowAdderflow_iface_receiver_string__try_swallow interface{ add(n string) string }

type flowImplflow_iface_receiver_string__try_swallow struct{ base string }

func (a flowImplflow_iface_receiver_string__try_swallow) add(n string) string {rt.P("fixture.go:278:58 flowImplflow_iface_receiver_string__try_swallow.add")
	return a.base + n
}

func ctxTrySETrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:282:6 ctxTrySETrySwallow")
	defer func() {rt.P("fixture.go:283:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	var s flowAdderflow_iface_receiver_string__try_swallow = flowImplflow_iface_receiver_string__try_swallow{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
	panic("ctx")
}

func flow_iface_receiver_string__try_swallow() {rt.P("fixture.go:297:6 flow_iface_receiver_string__try_swallow")
	ctxS := sourceString()
	ctxTrySETrySwallow(ctxS)
}

type flowAdderflow_iface_receiver_string__try_return interface{ add(n string) string }

type flowImplflow_iface_receiver_string__try_return struct{ base string }

func (a flowImplflow_iface_receiver_string__try_return) add(n string) string {rt.P("fixture.go:306:57 flowImplflow_iface_receiver_string__try_return.add")
	return a.base + n
}

func ctxTrySETryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:310:6 ctxTrySETryReturn")
	defer func() {rt.P("fixture.go:311:8 func-lit")
		recover()
	}()
	var s flowAdderflow_iface_receiver_string__try_return = flowImplflow_iface_receiver_string__try_return{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
	return 1
}

func flow_iface_receiver_string__try_return() {rt.P("fixture.go:323:6 flow_iface_receiver_string__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySETryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAdderflow_iface_receiver_string__try_finally interface{ add(n string) string }

type flowImplflow_iface_receiver_string__try_finally struct{ base string }

func (a flowImplflow_iface_receiver_string__try_finally) add(n string) string {rt.P("fixture.go:334:58 flowImplflow_iface_receiver_string__try_finally.add")
	return a.base + n
}

func ctxTrySETryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:338:6 ctxTrySETryFinally")
	defer func() {rt.P("fixture.go:339:8 func-lit")
		ctxR++
	}()
	var s flowAdderflow_iface_receiver_string__try_finally = flowImplflow_iface_receiver_string__try_finally{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
	return 0
}

func flow_iface_receiver_string__try_finally() {rt.P("fixture.go:351:6 flow_iface_receiver_string__try_finally")
	ctxS := sourceString()
	ctxV := ctxTrySETryFinally(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAdderctrl_2__try_rethrow interface{ add(n string) string }

type flowImplctrl_2__try_rethrow struct{ base string }

func (a flowImplctrl_2__try_rethrow) add(n string) string {rt.P("fixture.go:362:38 flowImplctrl_2__try_rethrow.add")
	return a.base + n
}

func ctxTrySCTryRethrow(ctxSrc string) {rt.P("fixture.go:366:6 ctxTrySCTryRethrow")
	defer func() {rt.P("fixture.go:367:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			panic(ctxE)
		}
	}()
	var s flowAdderctrl_2__try_rethrow = flowImplctrl_2__try_rethrow{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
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

type flowAdderctrl_2__try_swallow interface{ add(n string) string }

type flowImplctrl_2__try_swallow struct{ base string }

func (a flowImplctrl_2__try_swallow) add(n string) string {rt.P("fixture.go:393:38 flowImplctrl_2__try_swallow.add")
	return a.base + n
}

func ctxTrySCTrySwallow(ctxSrc string) (ctxR int) {rt.P("fixture.go:397:6 ctxTrySCTrySwallow")
	defer func() {rt.P("fixture.go:398:8 func-lit")
		if ctxE := recover(); ctxE != nil {
			ctxR = 0
		}
	}()
	var s flowAdderctrl_2__try_swallow = flowImplctrl_2__try_swallow{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
	panic("ctx")
}

func ctrl_2__try_swallow() {rt.P("fixture.go:412:6 ctrl_2__try_swallow")
	ctxS := sourceString()
	ctxTrySCTrySwallow(ctxS)
}

type flowAdderctrl_2__try_return interface{ add(n string) string }

type flowImplctrl_2__try_return struct{ base string }

func (a flowImplctrl_2__try_return) add(n string) string {rt.P("fixture.go:421:37 flowImplctrl_2__try_return.add")
	return a.base + n
}

func ctxTrySCTryReturn(ctxSrc string) (ctxR int) {rt.P("fixture.go:425:6 ctxTrySCTryReturn")
	defer func() {rt.P("fixture.go:426:8 func-lit")
		recover()
	}()
	var s flowAdderctrl_2__try_return = flowImplctrl_2__try_return{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
	return 1
}

func ctrl_2__try_return() {rt.P("fixture.go:438:6 ctrl_2__try_return")
	ctxS := sourceString()
	ctxV := ctxTrySCTryReturn(ctxS)
	ctxW := ctxV + 1
	_ = ctxW
}

type flowAdderctrl_2__try_finally interface{ add(n string) string }

type flowImplctrl_2__try_finally struct{ base string }

func (a flowImplctrl_2__try_finally) add(n string) string {rt.P("fixture.go:449:38 flowImplctrl_2__try_finally.add")
	return a.base + n
}

func ctxTrySCTryFinally(ctxSrc string) (ctxR int) {rt.P("fixture.go:453:6 ctxTrySCTryFinally")
	defer func() {rt.P("fixture.go:454:8 func-lit")
		ctxR++
	}()
	var s flowAdderctrl_2__try_finally = flowImplctrl_2__try_finally{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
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
	"flow_iface_receiver__try_rethrow": flow_iface_receiver__try_rethrow,
	"flow_iface_receiver__try_swallow": flow_iface_receiver__try_swallow,
	"flow_iface_receiver__try_return": flow_iface_receiver__try_return,
	"flow_iface_receiver__try_finally": flow_iface_receiver__try_finally,
	"ctrl_1__try_rethrow": ctrl_1__try_rethrow,
	"ctrl_1__try_swallow": ctrl_1__try_swallow,
	"ctrl_1__try_return": ctrl_1__try_return,
	"ctrl_1__try_finally": ctrl_1__try_finally,
	"flow_iface_receiver_string__try_rethrow": flow_iface_receiver_string__try_rethrow,
	"flow_iface_receiver_string__try_swallow": flow_iface_receiver_string__try_swallow,
	"flow_iface_receiver_string__try_return": flow_iface_receiver_string__try_return,
	"flow_iface_receiver_string__try_finally": flow_iface_receiver_string__try_finally,
	"ctrl_2__try_rethrow": ctrl_2__try_rethrow,
	"ctrl_2__try_swallow": ctrl_2__try_swallow,
	"ctrl_2__try_return": ctrl_2__try_return,
	"ctrl_2__try_finally": ctrl_2__try_finally,
}
