package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_bound_receiver__call_generic struct{ base int }

func (a flowAcc_flow_bound_receiver__call_generic) add(n int) int {rt.P("fixture.go:15:52 flowAcc_flow_bound_receiver__call_generic.add")
	return a.base + n
}

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:19:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__call_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func ctxCallECallGeneric(ctxArg int) int {rt.P("fixture.go:29:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenECallGenericIn(ctxSIn)
	return ctxRIn
}

func flow_bound_receiver__call_generic() {rt.P("fixture.go:35:6 flow_bound_receiver__call_generic")
	ctxS := source()
	ctxR := ctxCallECallGeneric(ctxS)
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__call_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__call_iface) add(n int) int {rt.P("fixture.go:43:50 flowAcc_flow_bound_receiver__call_iface.add")
	return a.base + n
}

type ctxRunnerECallIfaceIn interface{ Run(src int) int }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:51:28 ctxImplECallIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__call_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func ctxCallECallIface(ctxArg int) int {rt.P("fixture.go:60:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_bound_receiver__call_iface() {rt.P("fixture.go:67:6 flow_bound_receiver__call_iface")
	ctxS := source()
	ctxR := ctxCallECallIface(ctxS)
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__call_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__call_closure) add(n int) int {rt.P("fixture.go:75:52 flowAcc_flow_bound_receiver__call_closure.add")
	return a.base + n
}

func ctxCallECallClosure(ctxArg int) int {rt.P("fixture.go:79:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:81:13 func-lit")
		acc := flowAcc_flow_bound_receiver__call_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_bound_receiver__call_closure() {rt.P("fixture.go:93:6 flow_bound_receiver__call_closure")
	ctxS := source()
	ctxR := ctxCallECallClosure(ctxS)
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__generic_call struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_call) add(n int) int {rt.P("fixture.go:101:52 flowAcc_flow_bound_receiver__generic_call.add")
	return a.base + n
}

func ctxCallEGenericCallIn(ctxSrc int) int {rt.P("fixture.go:105:6 ctxCallEGenericCallIn")
	acc := flowAcc_flow_bound_receiver__generic_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__generic_call() {rt.P("fixture.go:114:6 flow_bound_receiver__generic_call")
	ctxS := source()
	ctxR := ctxGenEGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:120:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallEGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowAcc_flow_bound_receiver__generic_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_iface) add(n int) int {rt.P("fixture.go:129:53 flowAcc_flow_bound_receiver__generic_iface.add")
	return a.base + n
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) int }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:137:31 ctxImplEGenericIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__generic_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__generic_iface() {rt.P("fixture.go:146:6 flow_bound_receiver__generic_iface")
	ctxS := source()
	ctxR := ctxGenEGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:152:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowAcc_flow_bound_receiver__generic_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_closure) add(n int) int {rt.P("fixture.go:162:55 flowAcc_flow_bound_receiver__generic_closure.add")
	return a.base + n
}

func flow_bound_receiver__generic_closure() {rt.P("fixture.go:166:6 flow_bound_receiver__generic_closure")
	ctxS := source()
	ctxR := ctxGenEGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:172:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:175:13 func-lit")
		acc := flowAcc_flow_bound_receiver__generic_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowAcc_flow_bound_receiver__iface_call struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_call) add(n int) int {rt.P("fixture.go:189:50 flowAcc_flow_bound_receiver__iface_call.add")
	return a.base + n
}

func ctxCallEIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:193:6 ctxCallEIfaceCallIn")
	acc := flowAcc_flow_bound_receiver__iface_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

type ctxRunnerEIfaceCall interface{ Run(src int) int }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:206:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallEIfaceCallIn(ctxSIn)
	return ctxRIn
}

func flow_bound_receiver__iface_call() {rt.P("fixture.go:212:6 flow_bound_receiver__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_bound_receiver__iface_generic struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_generic) add(n int) int {rt.P("fixture.go:221:53 flowAcc_flow_bound_receiver__iface_generic.add")
	return a.base + n
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:225:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__iface_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) int }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:239:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenEIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func flow_bound_receiver__iface_generic() {rt.P("fixture.go:245:6 flow_bound_receiver__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_bound_receiver__iface_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_closure) add(n int) int {rt.P("fixture.go:254:53 flowAcc_flow_bound_receiver__iface_closure.add")
	return a.base + n
}

type ctxRunnerEIfaceClosure interface{ Run(src int) int }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:262:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:264:13 func-lit")
		acc := flowAcc_flow_bound_receiver__iface_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_bound_receiver__iface_closure() {rt.P("fixture.go:276:6 flow_bound_receiver__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_bound_receiver__closure_call struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_call) add(n int) int {rt.P("fixture.go:285:52 flowAcc_flow_bound_receiver__closure_call.add")
	return a.base + n
}

func ctxCallEClosureCallIn(ctxSrc int) int {rt.P("fixture.go:289:6 ctxCallEClosureCallIn")
	acc := flowAcc_flow_bound_receiver__closure_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__closure_call() {rt.P("fixture.go:298:6 flow_bound_receiver__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:300:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallEClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__closure_generic struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_generic) add(n int) int {rt.P("fixture.go:311:55 flowAcc_flow_bound_receiver__closure_generic.add")
	return a.base + n
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:315:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__closure_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__closure_generic() {rt.P("fixture.go:325:6 flow_bound_receiver__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:327:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenEClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__closure_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_iface) add(n int) int {rt.P("fixture.go:338:53 flowAcc_flow_bound_receiver__closure_iface.add")
	return a.base + n
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) int }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:346:31 ctxImplEClosureIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__closure_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__closure_iface() {rt.P("fixture.go:355:6 flow_bound_receiver__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:357:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__field_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__field_closure) add(n int) int {rt.P("fixture.go:369:53 flowAcc_flow_bound_receiver__field_closure.add")
	return a.base + n
}

type ctxBoxEFieldClosure struct{ f int }

func (ctxB *ctxBoxEFieldClosure) Run(ctxArg int) {rt.P("fixture.go:375:34 ctxBoxEFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:377:13 func-lit")
		acc := flowAcc_flow_bound_receiver__field_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func flow_bound_receiver__field_closure() {rt.P("fixture.go:389:6 flow_bound_receiver__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__closure_field struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_field) add(n int) int {rt.P("fixture.go:399:53 flowAcc_flow_bound_receiver__closure_field.add")
	return a.base + n
}

type ctxBoxEClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxEClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:405:38 ctxBoxEClosureFieldIn.Run")
	acc := flowAcc_flow_bound_receiver__closure_field{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	ctxBIn.f = r
}

func flow_bound_receiver__closure_field() {rt.P("fixture.go:414:6 flow_bound_receiver__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:416:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__field_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__field_iface) add(n int) int {rt.P("fixture.go:429:51 flowAcc_flow_bound_receiver__field_iface.add")
	return a.base + n
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) int }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:437:29 ctxImplEFieldIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__field_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

type ctxBoxEFieldIface struct{ f int }

func (ctxB *ctxBoxEFieldIface) Run(ctxArg int) {rt.P("fixture.go:448:32 ctxBoxEFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func flow_bound_receiver__field_iface() {rt.P("fixture.go:455:6 flow_bound_receiver__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__iface_field struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_field) add(n int) int {rt.P("fixture.go:465:51 flowAcc_flow_bound_receiver__iface_field.add")
	return a.base + n
}

type ctxBoxEIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxEIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:471:36 ctxBoxEIfaceFieldIn.Run")
	acc := flowAcc_flow_bound_receiver__iface_field{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	ctxBIn.f = r
}

type ctxRunnerEIfaceField interface{ Run(src int) int }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) int {rt.P("fixture.go:484:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func flow_bound_receiver__iface_field() {rt.P("fixture.go:492:6 flow_bound_receiver__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_bound_receiver__ref_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__ref_closure) add(n int) int {rt.P("fixture.go:501:51 flowAcc_flow_bound_receiver__ref_closure.add")
	return a.base + n
}

func ctxOutERefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:505:6 ctxOutERefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:507:13 func-lit")
		acc := flowAcc_flow_bound_receiver__ref_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func flow_bound_receiver__ref_closure() {rt.P("fixture.go:519:6 flow_bound_receiver__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutERefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__closure_ref struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_ref) add(n int) int {rt.P("fixture.go:529:51 flowAcc_flow_bound_receiver__closure_ref.add")
	return a.base + n
}

func ctxOutEClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:533:6 ctxOutEClosureRefIn")
	acc := flowAcc_flow_bound_receiver__closure_ref{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	*ctxOIn = r
}

func flow_bound_receiver__closure_ref() {rt.P("fixture.go:542:6 flow_bound_receiver__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:544:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutEClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__ref_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__ref_iface) add(n int) int {rt.P("fixture.go:557:49 flowAcc_flow_bound_receiver__ref_iface.add")
	return a.base + n
}

type ctxRunnerERefIfaceIn interface{ Run(src int) int }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:565:27 ctxImplERefIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__ref_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func ctxOutERefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:574:6 ctxOutERefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func flow_bound_receiver__ref_iface() {rt.P("fixture.go:581:6 flow_bound_receiver__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutERefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__iface_ref struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_ref) add(n int) int {rt.P("fixture.go:591:49 flowAcc_flow_bound_receiver__iface_ref.add")
	return a.base + n
}

func ctxOutEIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:595:6 ctxOutEIfaceRefIn")
	acc := flowAcc_flow_bound_receiver__iface_ref{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	*ctxOIn = r
}

type ctxRunnerEIfaceRef interface{ Run(src int) int }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:608:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutEIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func flow_bound_receiver__iface_ref() {rt.P("fixture.go:616:6 flow_bound_receiver__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_bound_receiver__closure_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_closure) add(n int) int {rt.P("fixture.go:625:55 flowAcc_flow_bound_receiver__closure_closure.add")
	return a.base + n
}

func flow_bound_receiver__closure_closure() {rt.P("fixture.go:629:6 flow_bound_receiver__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:631:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:633:14 func-lit")
			acc := flowAcc_flow_bound_receiver__closure_closure{base: ctxSrc}
			f := acc.add
			acc.base = 20
			n := 30
			r := f(n)
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__iface_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_iface) add(n int) int {rt.P("fixture.go:650:51 flowAcc_flow_bound_receiver__iface_iface.add")
	return a.base + n
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) int }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:658:29 ctxImplEIfaceIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__iface_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

type ctxRunnerEIfaceIface interface{ Run(src int) int }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:671:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_bound_receiver__iface_iface() {rt.P("fixture.go:678:6 flow_bound_receiver__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_bound_receiver__generic_generic struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_generic) add(n int) int {rt.P("fixture.go:687:55 flowAcc_flow_bound_receiver__generic_generic.add")
	return a.base + n
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:691:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__generic_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__generic_generic() {rt.P("fixture.go:701:6 flow_bound_receiver__generic_generic")
	ctxS := source()
	ctxR := ctxGenEGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:707:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenEGenericGenericIn(ctxSIn)
	return ctxRIn
}

type flowAcc_ctrl_1__call_generic struct{ base int }

func (a flowAcc_ctrl_1__call_generic) add(n int) int {rt.P("fixture.go:716:39 flowAcc_ctrl_1__call_generic.add")
	return a.base + n
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:720:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__call_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctxCallCCallGeneric(ctxArg int) int {rt.P("fixture.go:730:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCCallGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__call_generic() {rt.P("fixture.go:736:6 ctrl_1__call_generic")
	ctxS := source()
	ctxR := ctxCallCCallGeneric(ctxS)
	sink(ctxR)
}

type flowAcc_ctrl_1__call_iface struct{ base int }

func (a flowAcc_ctrl_1__call_iface) add(n int) int {rt.P("fixture.go:744:37 flowAcc_ctrl_1__call_iface.add")
	return a.base + n
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) int }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:752:28 ctxImplCCallIfaceIn.Run")
	acc := flowAcc_ctrl_1__call_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctxCallCCallIface(ctxArg int) int {rt.P("fixture.go:761:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__call_iface() {rt.P("fixture.go:768:6 ctrl_1__call_iface")
	ctxS := source()
	ctxR := ctxCallCCallIface(ctxS)
	sink(ctxR)
}

type flowAcc_ctrl_1__call_closure struct{ base int }

func (a flowAcc_ctrl_1__call_closure) add(n int) int {rt.P("fixture.go:776:39 flowAcc_ctrl_1__call_closure.add")
	return a.base + n
}

func ctxCallCCallClosure(ctxArg int) int {rt.P("fixture.go:780:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:782:13 func-lit")
		acc := flowAcc_ctrl_1__call_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__call_closure() {rt.P("fixture.go:794:6 ctrl_1__call_closure")
	ctxS := source()
	ctxR := ctxCallCCallClosure(ctxS)
	sink(ctxR)
}

type flowAcc_ctrl_1__generic_call struct{ base int }

func (a flowAcc_ctrl_1__generic_call) add(n int) int {rt.P("fixture.go:802:39 flowAcc_ctrl_1__generic_call.add")
	return a.base + n
}

func ctxCallCGenericCallIn(ctxSrc int) int {rt.P("fixture.go:806:6 ctxCallCGenericCallIn")
	acc := flowAcc_ctrl_1__generic_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__generic_call() {rt.P("fixture.go:815:6 ctrl_1__generic_call")
	ctxS := source()
	ctxR := ctxGenCGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:821:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallCGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowAcc_ctrl_1__generic_iface struct{ base int }

func (a flowAcc_ctrl_1__generic_iface) add(n int) int {rt.P("fixture.go:830:40 flowAcc_ctrl_1__generic_iface.add")
	return a.base + n
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) int }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:838:31 ctxImplCGenericIfaceIn.Run")
	acc := flowAcc_ctrl_1__generic_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__generic_iface() {rt.P("fixture.go:847:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxR := ctxGenCGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:853:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowAcc_ctrl_1__generic_closure struct{ base int }

func (a flowAcc_ctrl_1__generic_closure) add(n int) int {rt.P("fixture.go:863:42 flowAcc_ctrl_1__generic_closure.add")
	return a.base + n
}

func ctrl_1__generic_closure() {rt.P("fixture.go:867:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxR := ctxGenCGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:873:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:876:13 func-lit")
		acc := flowAcc_ctrl_1__generic_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowAcc_ctrl_1__iface_call struct{ base int }

func (a flowAcc_ctrl_1__iface_call) add(n int) int {rt.P("fixture.go:890:37 flowAcc_ctrl_1__iface_call.add")
	return a.base + n
}

func ctxCallCIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:894:6 ctxCallCIfaceCallIn")
	acc := flowAcc_ctrl_1__iface_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

type ctxRunnerCIfaceCall interface{ Run(src int) int }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:907:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallCIfaceCallIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_call() {rt.P("fixture.go:913:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__iface_generic struct{ base int }

func (a flowAcc_ctrl_1__iface_generic) add(n int) int {rt.P("fixture.go:922:40 flowAcc_ctrl_1__iface_generic.add")
	return a.base + n
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:926:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__iface_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) int }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:940:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_generic() {rt.P("fixture.go:946:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__iface_closure struct{ base int }

func (a flowAcc_ctrl_1__iface_closure) add(n int) int {rt.P("fixture.go:955:40 flowAcc_ctrl_1__iface_closure.add")
	return a.base + n
}

type ctxRunnerCIfaceClosure interface{ Run(src int) int }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:963:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:965:13 func-lit")
		acc := flowAcc_ctrl_1__iface_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__iface_closure() {rt.P("fixture.go:977:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__closure_call struct{ base int }

func (a flowAcc_ctrl_1__closure_call) add(n int) int {rt.P("fixture.go:986:39 flowAcc_ctrl_1__closure_call.add")
	return a.base + n
}

func ctxCallCClosureCallIn(ctxSrc int) int {rt.P("fixture.go:990:6 ctxCallCClosureCallIn")
	acc := flowAcc_ctrl_1__closure_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__closure_call() {rt.P("fixture.go:999:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1001:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallCClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__closure_generic struct{ base int }

func (a flowAcc_ctrl_1__closure_generic) add(n int) int {rt.P("fixture.go:1012:42 flowAcc_ctrl_1__closure_generic.add")
	return a.base + n
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1016:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__closure_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__closure_generic() {rt.P("fixture.go:1026:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1028:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenCClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__closure_iface struct{ base int }

func (a flowAcc_ctrl_1__closure_iface) add(n int) int {rt.P("fixture.go:1039:40 flowAcc_ctrl_1__closure_iface.add")
	return a.base + n
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) int }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1047:31 ctxImplCClosureIfaceIn.Run")
	acc := flowAcc_ctrl_1__closure_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__closure_iface() {rt.P("fixture.go:1056:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1058:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__field_closure struct{ base int }

func (a flowAcc_ctrl_1__field_closure) add(n int) int {rt.P("fixture.go:1070:40 flowAcc_ctrl_1__field_closure.add")
	return a.base + n
}

type ctxBoxCFieldClosure struct{ f int }

func (ctxB *ctxBoxCFieldClosure) Run(ctxArg int) {rt.P("fixture.go:1076:34 ctxBoxCFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1078:13 func-lit")
		acc := flowAcc_ctrl_1__field_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func ctrl_1__field_closure() {rt.P("fixture.go:1090:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_ctrl_1__closure_field struct{ base int }

func (a flowAcc_ctrl_1__closure_field) add(n int) int {rt.P("fixture.go:1100:40 flowAcc_ctrl_1__closure_field.add")
	return a.base + n
}

type ctxBoxCClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxCClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1106:38 ctxBoxCClosureFieldIn.Run")
	acc := flowAcc_ctrl_1__closure_field{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	ctxBIn.f = r
}

func ctrl_1__closure_field() {rt.P("fixture.go:1115:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1117:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__field_iface struct{ base int }

func (a flowAcc_ctrl_1__field_iface) add(n int) int {rt.P("fixture.go:1130:38 flowAcc_ctrl_1__field_iface.add")
	return a.base + n
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) int }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1138:29 ctxImplCFieldIfaceIn.Run")
	acc := flowAcc_ctrl_1__field_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

type ctxBoxCFieldIface struct{ f int }

func (ctxB *ctxBoxCFieldIface) Run(ctxArg int) {rt.P("fixture.go:1149:32 ctxBoxCFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func ctrl_1__field_iface() {rt.P("fixture.go:1156:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_ctrl_1__iface_field struct{ base int }

func (a flowAcc_ctrl_1__iface_field) add(n int) int {rt.P("fixture.go:1166:38 flowAcc_ctrl_1__iface_field.add")
	return a.base + n
}

type ctxBoxCIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxCIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1172:36 ctxBoxCIfaceFieldIn.Run")
	acc := flowAcc_ctrl_1__iface_field{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	ctxBIn.f = r
}

type ctxRunnerCIfaceField interface{ Run(src int) int }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) int {rt.P("fixture.go:1185:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func ctrl_1__iface_field() {rt.P("fixture.go:1193:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__ref_closure struct{ base int }

func (a flowAcc_ctrl_1__ref_closure) add(n int) int {rt.P("fixture.go:1202:38 flowAcc_ctrl_1__ref_closure.add")
	return a.base + n
}

func ctxOutCRefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:1206:6 ctxOutCRefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1208:13 func-lit")
		acc := flowAcc_ctrl_1__ref_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1220:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAcc_ctrl_1__closure_ref struct{ base int }

func (a flowAcc_ctrl_1__closure_ref) add(n int) int {rt.P("fixture.go:1230:38 flowAcc_ctrl_1__closure_ref.add")
	return a.base + n
}

func ctxOutCClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1234:6 ctxOutCClosureRefIn")
	acc := flowAcc_ctrl_1__closure_ref{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	*ctxOIn = r
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1243:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1245:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutCClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__ref_iface struct{ base int }

func (a flowAcc_ctrl_1__ref_iface) add(n int) int {rt.P("fixture.go:1258:36 flowAcc_ctrl_1__ref_iface.add")
	return a.base + n
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) int }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1266:27 ctxImplCRefIfaceIn.Run")
	acc := flowAcc_ctrl_1__ref_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctxOutCRefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:1275:6 ctxOutCRefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1282:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAcc_ctrl_1__iface_ref struct{ base int }

func (a flowAcc_ctrl_1__iface_ref) add(n int) int {rt.P("fixture.go:1292:36 flowAcc_ctrl_1__iface_ref.add")
	return a.base + n
}

func ctxOutCIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1296:6 ctxOutCIfaceRefIn")
	acc := flowAcc_ctrl_1__iface_ref{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	*ctxOIn = r
}

type ctxRunnerCIfaceRef interface{ Run(src int) int }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:1309:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutCIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1317:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__closure_closure struct{ base int }

func (a flowAcc_ctrl_1__closure_closure) add(n int) int {rt.P("fixture.go:1326:42 flowAcc_ctrl_1__closure_closure.add")
	return a.base + n
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1330:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1332:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:1334:14 func-lit")
			acc := flowAcc_ctrl_1__closure_closure{base: 10}
			f := acc.add
			acc.base = ctxSrc
			n := 30
			r := f(n)
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__iface_iface struct{ base int }

func (a flowAcc_ctrl_1__iface_iface) add(n int) int {rt.P("fixture.go:1351:38 flowAcc_ctrl_1__iface_iface.add")
	return a.base + n
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) int }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1359:29 ctxImplCIfaceIfaceIn.Run")
	acc := flowAcc_ctrl_1__iface_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

type ctxRunnerCIfaceIface interface{ Run(src int) int }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:1372:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1379:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__generic_generic struct{ base int }

func (a flowAcc_ctrl_1__generic_generic) add(n int) int {rt.P("fixture.go:1388:42 flowAcc_ctrl_1__generic_generic.add")
	return a.base + n
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1392:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__generic_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1402:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxR := ctxGenCGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1408:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenCGenericGenericIn(ctxSIn)
	return ctxRIn
}

var flowVariants = map[string]func(){
	"flow_bound_receiver__call_generic": flow_bound_receiver__call_generic,
	"flow_bound_receiver__call_iface": flow_bound_receiver__call_iface,
	"flow_bound_receiver__call_closure": flow_bound_receiver__call_closure,
	"flow_bound_receiver__generic_call": flow_bound_receiver__generic_call,
	"flow_bound_receiver__generic_iface": flow_bound_receiver__generic_iface,
	"flow_bound_receiver__generic_closure": flow_bound_receiver__generic_closure,
	"flow_bound_receiver__iface_call": flow_bound_receiver__iface_call,
	"flow_bound_receiver__iface_generic": flow_bound_receiver__iface_generic,
	"flow_bound_receiver__iface_closure": flow_bound_receiver__iface_closure,
	"flow_bound_receiver__closure_call": flow_bound_receiver__closure_call,
	"flow_bound_receiver__closure_generic": flow_bound_receiver__closure_generic,
	"flow_bound_receiver__closure_iface": flow_bound_receiver__closure_iface,
	"flow_bound_receiver__field_closure": flow_bound_receiver__field_closure,
	"flow_bound_receiver__closure_field": flow_bound_receiver__closure_field,
	"flow_bound_receiver__field_iface": flow_bound_receiver__field_iface,
	"flow_bound_receiver__iface_field": flow_bound_receiver__iface_field,
	"flow_bound_receiver__ref_closure": flow_bound_receiver__ref_closure,
	"flow_bound_receiver__closure_ref": flow_bound_receiver__closure_ref,
	"flow_bound_receiver__ref_iface": flow_bound_receiver__ref_iface,
	"flow_bound_receiver__iface_ref": flow_bound_receiver__iface_ref,
	"flow_bound_receiver__closure_closure": flow_bound_receiver__closure_closure,
	"flow_bound_receiver__iface_iface": flow_bound_receiver__iface_iface,
	"flow_bound_receiver__generic_generic": flow_bound_receiver__generic_generic,
	"ctrl_1__call_generic": ctrl_1__call_generic,
	"ctrl_1__call_iface": ctrl_1__call_iface,
	"ctrl_1__call_closure": ctrl_1__call_closure,
	"ctrl_1__generic_call": ctrl_1__generic_call,
	"ctrl_1__generic_iface": ctrl_1__generic_iface,
	"ctrl_1__generic_closure": ctrl_1__generic_closure,
	"ctrl_1__iface_call": ctrl_1__iface_call,
	"ctrl_1__iface_generic": ctrl_1__iface_generic,
	"ctrl_1__iface_closure": ctrl_1__iface_closure,
	"ctrl_1__closure_call": ctrl_1__closure_call,
	"ctrl_1__closure_generic": ctrl_1__closure_generic,
	"ctrl_1__closure_iface": ctrl_1__closure_iface,
	"ctrl_1__field_closure": ctrl_1__field_closure,
	"ctrl_1__closure_field": ctrl_1__closure_field,
	"ctrl_1__field_iface": ctrl_1__field_iface,
	"ctrl_1__iface_field": ctrl_1__iface_field,
	"ctrl_1__ref_closure": ctrl_1__ref_closure,
	"ctrl_1__closure_ref": ctrl_1__closure_ref,
	"ctrl_1__ref_iface": ctrl_1__ref_iface,
	"ctrl_1__iface_ref": ctrl_1__iface_ref,
	"ctrl_1__closure_closure": ctrl_1__closure_closure,
	"ctrl_1__iface_iface": ctrl_1__iface_iface,
	"ctrl_1__generic_generic": ctrl_1__generic_generic,
}
