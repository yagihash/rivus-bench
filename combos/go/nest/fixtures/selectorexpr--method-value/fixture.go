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

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:19:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__call_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:29:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_bound_receiver__call_generic() {rt.P("fixture.go:34:6 flow_bound_receiver__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type flowAcc_flow_bound_receiver__call_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__call_iface) add(n int) int {rt.P("fixture.go:41:50 flowAcc_flow_bound_receiver__call_iface.add")
	return a.base + n
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:49:28 ctxImplECallIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__call_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:58:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_bound_receiver__call_iface() {rt.P("fixture.go:64:6 flow_bound_receiver__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

type flowAcc_flow_bound_receiver__call_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__call_closure) add(n int) int {rt.P("fixture.go:71:52 flowAcc_flow_bound_receiver__call_closure.add")
	return a.base + n
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:75:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:77:13 func-lit")
		acc := flowAcc_flow_bound_receiver__call_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

func flow_bound_receiver__call_closure() {rt.P("fixture.go:88:6 flow_bound_receiver__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

type flowAcc_flow_bound_receiver__generic_call struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_call) add(n int) int {rt.P("fixture.go:95:52 flowAcc_flow_bound_receiver__generic_call.add")
	return a.base + n
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:99:6 ctxCallEGenericCallIn")
	acc := flowAcc_flow_bound_receiver__generic_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__generic_call() {rt.P("fixture.go:108:6 flow_bound_receiver__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:113:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type flowAcc_flow_bound_receiver__generic_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_iface) add(n int) int {rt.P("fixture.go:121:53 flowAcc_flow_bound_receiver__generic_iface.add")
	return a.base + n
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:129:31 ctxImplEGenericIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__generic_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__generic_iface() {rt.P("fixture.go:138:6 flow_bound_receiver__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:143:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_flow_bound_receiver__generic_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_closure) add(n int) int {rt.P("fixture.go:152:55 flowAcc_flow_bound_receiver__generic_closure.add")
	return a.base + n
}

func flow_bound_receiver__generic_closure() {rt.P("fixture.go:156:6 flow_bound_receiver__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:161:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:164:13 func-lit")
		acc := flowAcc_flow_bound_receiver__generic_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

type flowAcc_flow_bound_receiver__iface_call struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_call) add(n int) int {rt.P("fixture.go:177:50 flowAcc_flow_bound_receiver__iface_call.add")
	return a.base + n
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:181:6 ctxCallEIfaceCallIn")
	acc := flowAcc_flow_bound_receiver__iface_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:194:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_bound_receiver__iface_call() {rt.P("fixture.go:199:6 flow_bound_receiver__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__iface_generic struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_generic) add(n int) int {rt.P("fixture.go:207:53 flowAcc_flow_bound_receiver__iface_generic.add")
	return a.base + n
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:211:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__iface_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:225:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_bound_receiver__iface_generic() {rt.P("fixture.go:230:6 flow_bound_receiver__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__iface_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_closure) add(n int) int {rt.P("fixture.go:238:53 flowAcc_flow_bound_receiver__iface_closure.add")
	return a.base + n
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:246:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:248:13 func-lit")
		acc := flowAcc_flow_bound_receiver__iface_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

func flow_bound_receiver__iface_closure() {rt.P("fixture.go:259:6 flow_bound_receiver__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__closure_call struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_call) add(n int) int {rt.P("fixture.go:267:52 flowAcc_flow_bound_receiver__closure_call.add")
	return a.base + n
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:271:6 ctxCallEClosureCallIn")
	acc := flowAcc_flow_bound_receiver__closure_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__closure_call() {rt.P("fixture.go:280:6 flow_bound_receiver__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:282:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__closure_generic struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_generic) add(n int) int {rt.P("fixture.go:291:55 flowAcc_flow_bound_receiver__closure_generic.add")
	return a.base + n
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:295:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__closure_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__closure_generic() {rt.P("fixture.go:305:6 flow_bound_receiver__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:307:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__closure_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_iface) add(n int) int {rt.P("fixture.go:316:53 flowAcc_flow_bound_receiver__closure_iface.add")
	return a.base + n
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:324:31 ctxImplEClosureIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__closure_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__closure_iface() {rt.P("fixture.go:333:6 flow_bound_receiver__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:335:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__field_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__field_closure) add(n int) int {rt.P("fixture.go:345:53 flowAcc_flow_bound_receiver__field_closure.add")
	return a.base + n
}

type ctxBoxEFieldClosure struct{ f int }

func flow_bound_receiver__field_closure() {rt.P("fixture.go:351:6 flow_bound_receiver__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:357:13 func-lit")
		acc := flowAcc_flow_bound_receiver__field_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

type flowAcc_flow_bound_receiver__closure_field struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_field) add(n int) int {rt.P("fixture.go:370:53 flowAcc_flow_bound_receiver__closure_field.add")
	return a.base + n
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_bound_receiver__closure_field() {rt.P("fixture.go:376:6 flow_bound_receiver__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:378:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		acc := flowAcc_flow_bound_receiver__closure_field{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__field_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__field_iface) add(n int) int {rt.P("fixture.go:395:51 flowAcc_flow_bound_receiver__field_iface.add")
	return a.base + n
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:403:29 ctxImplEFieldIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__field_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type ctxBoxEFieldIface struct{ f int }

func flow_bound_receiver__field_iface() {rt.P("fixture.go:414:6 flow_bound_receiver__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_flow_bound_receiver__iface_field struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_field) add(n int) int {rt.P("fixture.go:426:51 flowAcc_flow_bound_receiver__iface_field.add")
	return a.base + n
}

type ctxBoxEIfaceFieldIn struct{ f int }

type ctxRunnerEIfaceField interface{ Run(src int) }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:436:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	acc := flowAcc_flow_bound_receiver__iface_field{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__iface_field() {rt.P("fixture.go:449:6 flow_bound_receiver__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__ref_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__ref_closure) add(n int) int {rt.P("fixture.go:457:51 flowAcc_flow_bound_receiver__ref_closure.add")
	return a.base + n
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:461:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_bound_receiver__ref_closure() {rt.P("fixture.go:465:6 flow_bound_receiver__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:471:13 func-lit")
		acc := flowAcc_flow_bound_receiver__ref_closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

type flowAcc_flow_bound_receiver__closure_ref struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_ref) add(n int) int {rt.P("fixture.go:484:51 flowAcc_flow_bound_receiver__closure_ref.add")
	return a.base + n
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:488:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_bound_receiver__closure_ref() {rt.P("fixture.go:492:6 flow_bound_receiver__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:494:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		acc := flowAcc_flow_bound_receiver__closure_ref{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__ref_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__ref_iface) add(n int) int {rt.P("fixture.go:511:49 flowAcc_flow_bound_receiver__ref_iface.add")
	return a.base + n
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:519:27 ctxImplERefIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__ref_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:528:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_bound_receiver__ref_iface() {rt.P("fixture.go:532:6 flow_bound_receiver__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_flow_bound_receiver__iface_ref struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_ref) add(n int) int {rt.P("fixture.go:544:49 flowAcc_flow_bound_receiver__iface_ref.add")
	return a.base + n
}

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:548:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:556:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	acc := flowAcc_flow_bound_receiver__iface_ref{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__iface_ref() {rt.P("fixture.go:569:6 flow_bound_receiver__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__closure_closure struct{ base int }

func (a flowAcc_flow_bound_receiver__closure_closure) add(n int) int {rt.P("fixture.go:577:55 flowAcc_flow_bound_receiver__closure_closure.add")
	return a.base + n
}

func flow_bound_receiver__closure_closure() {rt.P("fixture.go:581:6 flow_bound_receiver__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:583:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:585:14 func-lit")
			acc := flowAcc_flow_bound_receiver__closure_closure{base: ctxSrc}
			f := acc.add
			acc.base = 20
			n := 30
			r := f(n)
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__iface_iface struct{ base int }

func (a flowAcc_flow_bound_receiver__iface_iface) add(n int) int {rt.P("fixture.go:600:51 flowAcc_flow_bound_receiver__iface_iface.add")
	return a.base + n
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:608:29 ctxImplEIfaceIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver__iface_iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:621:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_bound_receiver__iface_iface() {rt.P("fixture.go:627:6 flow_bound_receiver__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__generic_generic struct{ base int }

func (a flowAcc_flow_bound_receiver__generic_generic) add(n int) int {rt.P("fixture.go:635:55 flowAcc_flow_bound_receiver__generic_generic.add")
	return a.base + n
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:639:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_flow_bound_receiver__generic_generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__generic_generic() {rt.P("fixture.go:649:6 flow_bound_receiver__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:654:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

type flowAcc_ctrl_1__call_generic struct{ base int }

func (a flowAcc_ctrl_1__call_generic) add(n int) int {rt.P("fixture.go:662:39 flowAcc_ctrl_1__call_generic.add")
	return a.base + n
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:666:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__call_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:676:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:681:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

type flowAcc_ctrl_1__call_iface struct{ base int }

func (a flowAcc_ctrl_1__call_iface) add(n int) int {rt.P("fixture.go:688:37 flowAcc_ctrl_1__call_iface.add")
	return a.base + n
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:696:28 ctxImplCCallIfaceIn.Run")
	acc := flowAcc_ctrl_1__call_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctxCallCCallIface(ctxArg int) {rt.P("fixture.go:705:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__call_iface() {rt.P("fixture.go:711:6 ctrl_1__call_iface")
	ctxS := source()
	ctxCallCCallIface(ctxS)
}

type flowAcc_ctrl_1__call_closure struct{ base int }

func (a flowAcc_ctrl_1__call_closure) add(n int) int {rt.P("fixture.go:718:39 flowAcc_ctrl_1__call_closure.add")
	return a.base + n
}

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:722:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:724:13 func-lit")
		acc := flowAcc_ctrl_1__call_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:735:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

type flowAcc_ctrl_1__generic_call struct{ base int }

func (a flowAcc_ctrl_1__generic_call) add(n int) int {rt.P("fixture.go:742:39 flowAcc_ctrl_1__generic_call.add")
	return a.base + n
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:746:6 ctxCallCGenericCallIn")
	acc := flowAcc_ctrl_1__generic_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__generic_call() {rt.P("fixture.go:755:6 ctrl_1__generic_call")
	ctxS := source()
	ctxGenCGenericCall(ctxS)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:760:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallCGenericCallIn(ctxSIn)
}

type flowAcc_ctrl_1__generic_iface struct{ base int }

func (a flowAcc_ctrl_1__generic_iface) add(n int) int {rt.P("fixture.go:768:40 flowAcc_ctrl_1__generic_iface.add")
	return a.base + n
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:776:31 ctxImplCGenericIfaceIn.Run")
	acc := flowAcc_ctrl_1__generic_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__generic_iface() {rt.P("fixture.go:785:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxGenCGenericIface(ctxS)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:790:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_ctrl_1__generic_closure struct{ base int }

func (a flowAcc_ctrl_1__generic_closure) add(n int) int {rt.P("fixture.go:799:42 flowAcc_ctrl_1__generic_closure.add")
	return a.base + n
}

func ctrl_1__generic_closure() {rt.P("fixture.go:803:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:808:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:811:13 func-lit")
		acc := flowAcc_ctrl_1__generic_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

type flowAcc_ctrl_1__iface_call struct{ base int }

func (a flowAcc_ctrl_1__iface_call) add(n int) int {rt.P("fixture.go:824:37 flowAcc_ctrl_1__iface_call.add")
	return a.base + n
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:828:6 ctxCallCIfaceCallIn")
	acc := flowAcc_ctrl_1__iface_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type ctxRunnerCIfaceCall interface{ Run(src int) }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) {rt.P("fixture.go:841:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallCIfaceCallIn(ctxSIn)
}

func ctrl_1__iface_call() {rt.P("fixture.go:846:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__iface_generic struct{ base int }

func (a flowAcc_ctrl_1__iface_generic) add(n int) int {rt.P("fixture.go:854:40 flowAcc_ctrl_1__iface_generic.add")
	return a.base + n
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:858:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__iface_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:872:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenCIfaceGenericIn(ctxSIn)
}

func ctrl_1__iface_generic() {rt.P("fixture.go:877:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__iface_closure struct{ base int }

func (a flowAcc_ctrl_1__iface_closure) add(n int) int {rt.P("fixture.go:885:40 flowAcc_ctrl_1__iface_closure.add")
	return a.base + n
}

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:893:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:895:13 func-lit")
		acc := flowAcc_ctrl_1__iface_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:906:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__closure_call struct{ base int }

func (a flowAcc_ctrl_1__closure_call) add(n int) int {rt.P("fixture.go:914:39 flowAcc_ctrl_1__closure_call.add")
	return a.base + n
}

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:918:6 ctxCallCClosureCallIn")
	acc := flowAcc_ctrl_1__closure_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__closure_call() {rt.P("fixture.go:927:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:929:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_ctrl_1__closure_generic struct{ base int }

func (a flowAcc_ctrl_1__closure_generic) add(n int) int {rt.P("fixture.go:938:42 flowAcc_ctrl_1__closure_generic.add")
	return a.base + n
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:942:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__closure_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:952:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:954:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_ctrl_1__closure_iface struct{ base int }

func (a flowAcc_ctrl_1__closure_iface) add(n int) int {rt.P("fixture.go:963:40 flowAcc_ctrl_1__closure_iface.add")
	return a.base + n
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:971:31 ctxImplCClosureIfaceIn.Run")
	acc := flowAcc_ctrl_1__closure_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__closure_iface() {rt.P("fixture.go:980:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:982:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAcc_ctrl_1__field_closure struct{ base int }

func (a flowAcc_ctrl_1__field_closure) add(n int) int {rt.P("fixture.go:992:40 flowAcc_ctrl_1__field_closure.add")
	return a.base + n
}

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:998:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1004:13 func-lit")
		acc := flowAcc_ctrl_1__field_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

type flowAcc_ctrl_1__closure_field struct{ base int }

func (a flowAcc_ctrl_1__closure_field) add(n int) int {rt.P("fixture.go:1017:40 flowAcc_ctrl_1__closure_field.add")
	return a.base + n
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:1023:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1025:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		acc := flowAcc_ctrl_1__closure_field{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_ctrl_1__field_iface struct{ base int }

func (a flowAcc_ctrl_1__field_iface) add(n int) int {rt.P("fixture.go:1042:38 flowAcc_ctrl_1__field_iface.add")
	return a.base + n
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1050:29 ctxImplCFieldIfaceIn.Run")
	acc := flowAcc_ctrl_1__field_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type ctxBoxCFieldIface struct{ f int }

func ctrl_1__field_iface() {rt.P("fixture.go:1061:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_ctrl_1__iface_field struct{ base int }

func (a flowAcc_ctrl_1__iface_field) add(n int) int {rt.P("fixture.go:1073:38 flowAcc_ctrl_1__iface_field.add")
	return a.base + n
}

type ctxBoxCIfaceFieldIn struct{ f int }

type ctxRunnerCIfaceField interface{ Run(src int) }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:1083:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	acc := flowAcc_ctrl_1__iface_field{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__iface_field() {rt.P("fixture.go:1096:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__ref_closure struct{ base int }

func (a flowAcc_ctrl_1__ref_closure) add(n int) int {rt.P("fixture.go:1104:38 flowAcc_ctrl_1__ref_closure.add")
	return a.base + n
}

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:1108:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1112:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1118:13 func-lit")
		acc := flowAcc_ctrl_1__ref_closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxClIn()
}

type flowAcc_ctrl_1__closure_ref struct{ base int }

func (a flowAcc_ctrl_1__closure_ref) add(n int) int {rt.P("fixture.go:1131:38 flowAcc_ctrl_1__closure_ref.add")
	return a.base + n
}

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1135:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1139:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1141:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		acc := flowAcc_ctrl_1__closure_ref{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_ctrl_1__ref_iface struct{ base int }

func (a flowAcc_ctrl_1__ref_iface) add(n int) int {rt.P("fixture.go:1158:36 flowAcc_ctrl_1__ref_iface.add")
	return a.base + n
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1166:27 ctxImplCRefIfaceIn.Run")
	acc := flowAcc_ctrl_1__ref_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctxStoreCRefIface(ctxP *int, ctxV int) {rt.P("fixture.go:1175:6 ctxStoreCRefIface")
	*ctxP = ctxV
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1179:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_ctrl_1__iface_ref struct{ base int }

func (a flowAcc_ctrl_1__iface_ref) add(n int) int {rt.P("fixture.go:1191:36 flowAcc_ctrl_1__iface_ref.add")
	return a.base + n
}

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1195:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:1203:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	acc := flowAcc_ctrl_1__iface_ref{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1216:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__closure_closure struct{ base int }

func (a flowAcc_ctrl_1__closure_closure) add(n int) int {rt.P("fixture.go:1224:42 flowAcc_ctrl_1__closure_closure.add")
	return a.base + n
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1228:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1230:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1232:14 func-lit")
			acc := flowAcc_ctrl_1__closure_closure{base: 10}
			f := acc.add
			acc.base = ctxSrc
			n := 30
			r := f(n)
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAcc_ctrl_1__iface_iface struct{ base int }

func (a flowAcc_ctrl_1__iface_iface) add(n int) int {rt.P("fixture.go:1247:38 flowAcc_ctrl_1__iface_iface.add")
	return a.base + n
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1255:29 ctxImplCIfaceIfaceIn.Run")
	acc := flowAcc_ctrl_1__iface_iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type ctxRunnerCIfaceIface interface{ Run(src int) }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) {rt.P("fixture.go:1268:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1274:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__generic_generic struct{ base int }

func (a flowAcc_ctrl_1__generic_generic) add(n int) int {rt.P("fixture.go:1282:42 flowAcc_ctrl_1__generic_generic.add")
	return a.base + n
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1286:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	acc := flowAcc_ctrl_1__generic_generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1296:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxGenCGenericGeneric(ctxS)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:1301:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenCGenericGenericIn(ctxSIn)
}

type flowAcc_flow_bound_receiver_string__call_generic struct{ base string }

func (a flowAcc_flow_bound_receiver_string__call_generic) add(n string) string {rt.P("fixture.go:1309:59 flowAcc_flow_bound_receiver_string__call_generic.add")
	return a.base + n
}

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1313:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_flow_bound_receiver_string__call_generic{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1323:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_bound_receiver_string__call_generic() {rt.P("fixture.go:1328:6 flow_bound_receiver_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type flowAcc_flow_bound_receiver_string__call_iface struct{ base string }

func (a flowAcc_flow_bound_receiver_string__call_iface) add(n string) string {rt.P("fixture.go:1335:57 flowAcc_flow_bound_receiver_string__call_iface.add")
	return a.base + n
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1343:29 ctxImplSECallIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver_string__call_iface{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1352:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_bound_receiver_string__call_iface() {rt.P("fixture.go:1358:6 flow_bound_receiver_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

type flowAcc_flow_bound_receiver_string__call_closure struct{ base string }

func (a flowAcc_flow_bound_receiver_string__call_closure) add(n string) string {rt.P("fixture.go:1365:59 flowAcc_flow_bound_receiver_string__call_closure.add")
	return a.base + n
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1369:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1371:13 func-lit")
		acc := flowAcc_flow_bound_receiver_string__call_closure{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

func flow_bound_receiver_string__call_closure() {rt.P("fixture.go:1382:6 flow_bound_receiver_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

type flowAcc_flow_bound_receiver_string__generic_call struct{ base string }

func (a flowAcc_flow_bound_receiver_string__generic_call) add(n string) string {rt.P("fixture.go:1389:59 flowAcc_flow_bound_receiver_string__generic_call.add")
	return a.base + n
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1393:6 ctxCallSEGenericCallIn")
	acc := flowAcc_flow_bound_receiver_string__generic_call{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__generic_call() {rt.P("fixture.go:1402:6 flow_bound_receiver_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1407:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type flowAcc_flow_bound_receiver_string__generic_iface struct{ base string }

func (a flowAcc_flow_bound_receiver_string__generic_iface) add(n string) string {rt.P("fixture.go:1415:60 flowAcc_flow_bound_receiver_string__generic_iface.add")
	return a.base + n
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1423:32 ctxImplSEGenericIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver_string__generic_iface{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__generic_iface() {rt.P("fixture.go:1432:6 flow_bound_receiver_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1437:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_flow_bound_receiver_string__generic_closure struct{ base string }

func (a flowAcc_flow_bound_receiver_string__generic_closure) add(n string) string {rt.P("fixture.go:1446:62 flowAcc_flow_bound_receiver_string__generic_closure.add")
	return a.base + n
}

func flow_bound_receiver_string__generic_closure() {rt.P("fixture.go:1450:6 flow_bound_receiver_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1455:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1458:13 func-lit")
		acc := flowAcc_flow_bound_receiver_string__generic_closure{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAcc_flow_bound_receiver_string__iface_call struct{ base string }

func (a flowAcc_flow_bound_receiver_string__iface_call) add(n string) string {rt.P("fixture.go:1471:57 flowAcc_flow_bound_receiver_string__iface_call.add")
	return a.base + n
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1475:6 ctxCallSEIfaceCallIn")
	acc := flowAcc_flow_bound_receiver_string__iface_call{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1488:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_bound_receiver_string__iface_call() {rt.P("fixture.go:1493:6 flow_bound_receiver_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver_string__iface_generic struct{ base string }

func (a flowAcc_flow_bound_receiver_string__iface_generic) add(n string) string {rt.P("fixture.go:1501:60 flowAcc_flow_bound_receiver_string__iface_generic.add")
	return a.base + n
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1505:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_flow_bound_receiver_string__iface_generic{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1519:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_bound_receiver_string__iface_generic() {rt.P("fixture.go:1524:6 flow_bound_receiver_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver_string__iface_closure struct{ base string }

func (a flowAcc_flow_bound_receiver_string__iface_closure) add(n string) string {rt.P("fixture.go:1532:60 flowAcc_flow_bound_receiver_string__iface_closure.add")
	return a.base + n
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1540:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1542:13 func-lit")
		acc := flowAcc_flow_bound_receiver_string__iface_closure{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

func flow_bound_receiver_string__iface_closure() {rt.P("fixture.go:1553:6 flow_bound_receiver_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver_string__closure_call struct{ base string }

func (a flowAcc_flow_bound_receiver_string__closure_call) add(n string) string {rt.P("fixture.go:1561:59 flowAcc_flow_bound_receiver_string__closure_call.add")
	return a.base + n
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1565:6 ctxCallSEClosureCallIn")
	acc := flowAcc_flow_bound_receiver_string__closure_call{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__closure_call() {rt.P("fixture.go:1574:6 flow_bound_receiver_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1576:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver_string__closure_generic struct{ base string }

func (a flowAcc_flow_bound_receiver_string__closure_generic) add(n string) string {rt.P("fixture.go:1585:62 flowAcc_flow_bound_receiver_string__closure_generic.add")
	return a.base + n
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1589:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_flow_bound_receiver_string__closure_generic{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__closure_generic() {rt.P("fixture.go:1599:6 flow_bound_receiver_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1601:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver_string__closure_iface struct{ base string }

func (a flowAcc_flow_bound_receiver_string__closure_iface) add(n string) string {rt.P("fixture.go:1610:60 flowAcc_flow_bound_receiver_string__closure_iface.add")
	return a.base + n
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1618:32 ctxImplSEClosureIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver_string__closure_iface{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__closure_iface() {rt.P("fixture.go:1627:6 flow_bound_receiver_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1629:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver_string__field_closure struct{ base string }

func (a flowAcc_flow_bound_receiver_string__field_closure) add(n string) string {rt.P("fixture.go:1639:60 flowAcc_flow_bound_receiver_string__field_closure.add")
	return a.base + n
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_bound_receiver_string__field_closure() {rt.P("fixture.go:1645:6 flow_bound_receiver_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1651:13 func-lit")
		acc := flowAcc_flow_bound_receiver_string__field_closure{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAcc_flow_bound_receiver_string__closure_field struct{ base string }

func (a flowAcc_flow_bound_receiver_string__closure_field) add(n string) string {rt.P("fixture.go:1664:60 flowAcc_flow_bound_receiver_string__closure_field.add")
	return a.base + n
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_bound_receiver_string__closure_field() {rt.P("fixture.go:1670:6 flow_bound_receiver_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1672:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		acc := flowAcc_flow_bound_receiver_string__closure_field{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver_string__field_iface struct{ base string }

func (a flowAcc_flow_bound_receiver_string__field_iface) add(n string) string {rt.P("fixture.go:1689:58 flowAcc_flow_bound_receiver_string__field_iface.add")
	return a.base + n
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1697:30 ctxImplSEFieldIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver_string__field_iface{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_bound_receiver_string__field_iface() {rt.P("fixture.go:1708:6 flow_bound_receiver_string__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEFieldIfaceIn = ctxImplSEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_flow_bound_receiver_string__iface_field struct{ base string }

func (a flowAcc_flow_bound_receiver_string__iface_field) add(n string) string {rt.P("fixture.go:1720:58 flowAcc_flow_bound_receiver_string__iface_field.add")
	return a.base + n
}

type ctxBoxSEIfaceFieldIn struct{ f string }

type ctxRunnerSEIfaceField interface{ Run(src string) }

type ctxImplSEIfaceField struct{}

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1730:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	acc := flowAcc_flow_bound_receiver_string__iface_field{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__iface_field() {rt.P("fixture.go:1743:6 flow_bound_receiver_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver_string__ref_closure struct{ base string }

func (a flowAcc_flow_bound_receiver_string__ref_closure) add(n string) string {rt.P("fixture.go:1751:58 flowAcc_flow_bound_receiver_string__ref_closure.add")
	return a.base + n
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1755:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_bound_receiver_string__ref_closure() {rt.P("fixture.go:1759:6 flow_bound_receiver_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1765:13 func-lit")
		acc := flowAcc_flow_bound_receiver_string__ref_closure{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAcc_flow_bound_receiver_string__closure_ref struct{ base string }

func (a flowAcc_flow_bound_receiver_string__closure_ref) add(n string) string {rt.P("fixture.go:1778:58 flowAcc_flow_bound_receiver_string__closure_ref.add")
	return a.base + n
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1782:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_bound_receiver_string__closure_ref() {rt.P("fixture.go:1786:6 flow_bound_receiver_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1788:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		acc := flowAcc_flow_bound_receiver_string__closure_ref{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver_string__ref_iface struct{ base string }

func (a flowAcc_flow_bound_receiver_string__ref_iface) add(n string) string {rt.P("fixture.go:1805:56 flowAcc_flow_bound_receiver_string__ref_iface.add")
	return a.base + n
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1813:28 ctxImplSERefIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver_string__ref_iface{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1822:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_bound_receiver_string__ref_iface() {rt.P("fixture.go:1826:6 flow_bound_receiver_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_flow_bound_receiver_string__iface_ref struct{ base string }

func (a flowAcc_flow_bound_receiver_string__iface_ref) add(n string) string {rt.P("fixture.go:1838:56 flowAcc_flow_bound_receiver_string__iface_ref.add")
	return a.base + n
}

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1842:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1850:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	acc := flowAcc_flow_bound_receiver_string__iface_ref{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__iface_ref() {rt.P("fixture.go:1863:6 flow_bound_receiver_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver_string__closure_closure struct{ base string }

func (a flowAcc_flow_bound_receiver_string__closure_closure) add(n string) string {rt.P("fixture.go:1871:62 flowAcc_flow_bound_receiver_string__closure_closure.add")
	return a.base + n
}

func flow_bound_receiver_string__closure_closure() {rt.P("fixture.go:1875:6 flow_bound_receiver_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1877:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1879:14 func-lit")
			acc := flowAcc_flow_bound_receiver_string__closure_closure{base: ctxSrc}
			f := acc.add
			acc.base = "c20"
			n := "c30"
			r := f(n)
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver_string__iface_iface struct{ base string }

func (a flowAcc_flow_bound_receiver_string__iface_iface) add(n string) string {rt.P("fixture.go:1894:58 flowAcc_flow_bound_receiver_string__iface_iface.add")
	return a.base + n
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1902:30 ctxImplSEIfaceIfaceIn.Run")
	acc := flowAcc_flow_bound_receiver_string__iface_iface{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:1915:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_bound_receiver_string__iface_iface() {rt.P("fixture.go:1921:6 flow_bound_receiver_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver_string__generic_generic struct{ base string }

func (a flowAcc_flow_bound_receiver_string__generic_generic) add(n string) string {rt.P("fixture.go:1929:62 flowAcc_flow_bound_receiver_string__generic_generic.add")
	return a.base + n
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1933:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_flow_bound_receiver_string__generic_generic{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__generic_generic() {rt.P("fixture.go:1943:6 flow_bound_receiver_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1948:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

type flowAcc_ctrl_2__call_generic struct{ base string }

func (a flowAcc_ctrl_2__call_generic) add(n string) string {rt.P("fixture.go:1956:39 flowAcc_ctrl_2__call_generic.add")
	return a.base + n
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1960:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_ctrl_2__call_generic{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:1970:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:1975:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

type flowAcc_ctrl_2__call_iface struct{ base string }

func (a flowAcc_ctrl_2__call_iface) add(n string) string {rt.P("fixture.go:1982:37 flowAcc_ctrl_2__call_iface.add")
	return a.base + n
}

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1990:29 ctxImplSCCallIfaceIn.Run")
	acc := flowAcc_ctrl_2__call_iface{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctxCallSCCallIface(ctxArg string) {rt.P("fixture.go:1999:6 ctxCallSCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCCallIfaceIn = ctxImplSCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__call_iface() {rt.P("fixture.go:2005:6 ctrl_2__call_iface")
	ctxS := sourceString()
	ctxCallSCCallIface(ctxS)
}

type flowAcc_ctrl_2__call_closure struct{ base string }

func (a flowAcc_ctrl_2__call_closure) add(n string) string {rt.P("fixture.go:2012:39 flowAcc_ctrl_2__call_closure.add")
	return a.base + n
}

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:2016:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2018:13 func-lit")
		acc := flowAcc_ctrl_2__call_closure{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:2029:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

type flowAcc_ctrl_2__generic_call struct{ base string }

func (a flowAcc_ctrl_2__generic_call) add(n string) string {rt.P("fixture.go:2036:39 flowAcc_ctrl_2__generic_call.add")
	return a.base + n
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:2040:6 ctxCallSCGenericCallIn")
	acc := flowAcc_ctrl_2__generic_call{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__generic_call() {rt.P("fixture.go:2049:6 ctrl_2__generic_call")
	ctxS := sourceString()
	ctxGenSCGenericCall(ctxS)
}

func ctxGenSCGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2054:6 ctxGenSCGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSCGenericCallIn(ctxSIn)
}

type flowAcc_ctrl_2__generic_iface struct{ base string }

func (a flowAcc_ctrl_2__generic_iface) add(n string) string {rt.P("fixture.go:2062:40 flowAcc_ctrl_2__generic_iface.add")
	return a.base + n
}

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2070:32 ctxImplSCGenericIfaceIn.Run")
	acc := flowAcc_ctrl_2__generic_iface{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__generic_iface() {rt.P("fixture.go:2079:6 ctrl_2__generic_iface")
	ctxS := sourceString()
	ctxGenSCGenericIface(ctxS)
}

func ctxGenSCGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2084:6 ctxGenSCGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCGenericIfaceIn = ctxImplSCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_ctrl_2__generic_closure struct{ base string }

func (a flowAcc_ctrl_2__generic_closure) add(n string) string {rt.P("fixture.go:2093:42 flowAcc_ctrl_2__generic_closure.add")
	return a.base + n
}

func ctrl_2__generic_closure() {rt.P("fixture.go:2097:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2102:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2105:13 func-lit")
		acc := flowAcc_ctrl_2__generic_closure{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAcc_ctrl_2__iface_call struct{ base string }

func (a flowAcc_ctrl_2__iface_call) add(n string) string {rt.P("fixture.go:2118:37 flowAcc_ctrl_2__iface_call.add")
	return a.base + n
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:2122:6 ctxCallSCIfaceCallIn")
	acc := flowAcc_ctrl_2__iface_call{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxRunnerSCIfaceCall interface{ Run(src string) }

type ctxImplSCIfaceCall struct{}

func (ctxImplSCIfaceCall) Run(ctxArg string) {rt.P("fixture.go:2135:27 ctxImplSCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSCIfaceCallIn(ctxSIn)
}

func ctrl_2__iface_call() {rt.P("fixture.go:2140:6 ctrl_2__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceCall = ctxImplSCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__iface_generic struct{ base string }

func (a flowAcc_ctrl_2__iface_generic) add(n string) string {rt.P("fixture.go:2148:40 flowAcc_ctrl_2__iface_generic.add")
	return a.base + n
}

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2152:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_ctrl_2__iface_generic{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxRunnerSCIfaceGeneric interface{ Run(src string) }

type ctxImplSCIfaceGeneric struct{}

func (ctxImplSCIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:2166:30 ctxImplSCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSCIfaceGenericIn(ctxSIn)
}

func ctrl_2__iface_generic() {rt.P("fixture.go:2171:6 ctrl_2__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceGeneric = ctxImplSCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__iface_closure struct{ base string }

func (a flowAcc_ctrl_2__iface_closure) add(n string) string {rt.P("fixture.go:2179:40 flowAcc_ctrl_2__iface_closure.add")
	return a.base + n
}

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:2187:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2189:13 func-lit")
		acc := flowAcc_ctrl_2__iface_closure{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:2200:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__closure_call struct{ base string }

func (a flowAcc_ctrl_2__closure_call) add(n string) string {rt.P("fixture.go:2208:39 flowAcc_ctrl_2__closure_call.add")
	return a.base + n
}

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:2212:6 ctxCallSCClosureCallIn")
	acc := flowAcc_ctrl_2__closure_call{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__closure_call() {rt.P("fixture.go:2221:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2223:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_ctrl_2__closure_generic struct{ base string }

func (a flowAcc_ctrl_2__closure_generic) add(n string) string {rt.P("fixture.go:2232:42 flowAcc_ctrl_2__closure_generic.add")
	return a.base + n
}

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2236:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_ctrl_2__closure_generic{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:2246:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2248:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAcc_ctrl_2__closure_iface struct{ base string }

func (a flowAcc_ctrl_2__closure_iface) add(n string) string {rt.P("fixture.go:2257:40 flowAcc_ctrl_2__closure_iface.add")
	return a.base + n
}

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2265:32 ctxImplSCClosureIfaceIn.Run")
	acc := flowAcc_ctrl_2__closure_iface{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__closure_iface() {rt.P("fixture.go:2274:6 ctrl_2__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2276:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSCClosureIfaceIn = ctxImplSCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAcc_ctrl_2__field_closure struct{ base string }

func (a flowAcc_ctrl_2__field_closure) add(n string) string {rt.P("fixture.go:2286:40 flowAcc_ctrl_2__field_closure.add")
	return a.base + n
}

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:2292:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2298:13 func-lit")
		acc := flowAcc_ctrl_2__field_closure{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAcc_ctrl_2__closure_field struct{ base string }

func (a flowAcc_ctrl_2__closure_field) add(n string) string {rt.P("fixture.go:2311:40 flowAcc_ctrl_2__closure_field.add")
	return a.base + n
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:2317:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2319:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		acc := flowAcc_ctrl_2__closure_field{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_ctrl_2__field_iface struct{ base string }

func (a flowAcc_ctrl_2__field_iface) add(n string) string {rt.P("fixture.go:2336:38 flowAcc_ctrl_2__field_iface.add")
	return a.base + n
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2344:30 ctxImplSCFieldIfaceIn.Run")
	acc := flowAcc_ctrl_2__field_iface{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxBoxSCFieldIface struct{ f string }

func ctrl_2__field_iface() {rt.P("fixture.go:2355:6 ctrl_2__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCFieldIfaceIn = ctxImplSCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_ctrl_2__iface_field struct{ base string }

func (a flowAcc_ctrl_2__iface_field) add(n string) string {rt.P("fixture.go:2367:38 flowAcc_ctrl_2__iface_field.add")
	return a.base + n
}

type ctxBoxSCIfaceFieldIn struct{ f string }

type ctxRunnerSCIfaceField interface{ Run(src string) }

type ctxImplSCIfaceField struct{}

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2377:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	acc := flowAcc_ctrl_2__iface_field{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2390:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__ref_closure struct{ base string }

func (a flowAcc_ctrl_2__ref_closure) add(n string) string {rt.P("fixture.go:2398:38 flowAcc_ctrl_2__ref_closure.add")
	return a.base + n
}

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2402:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:2406:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2412:13 func-lit")
		acc := flowAcc_ctrl_2__ref_closure{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAcc_ctrl_2__closure_ref struct{ base string }

func (a flowAcc_ctrl_2__closure_ref) add(n string) string {rt.P("fixture.go:2425:38 flowAcc_ctrl_2__closure_ref.add")
	return a.base + n
}

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2429:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:2433:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2435:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		acc := flowAcc_ctrl_2__closure_ref{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_ctrl_2__ref_iface struct{ base string }

func (a flowAcc_ctrl_2__ref_iface) add(n string) string {rt.P("fixture.go:2452:36 flowAcc_ctrl_2__ref_iface.add")
	return a.base + n
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2460:28 ctxImplSCRefIfaceIn.Run")
	acc := flowAcc_ctrl_2__ref_iface{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctxStoreSCRefIface(ctxP *string, ctxV string) {rt.P("fixture.go:2469:6 ctxStoreSCRefIface")
	*ctxP = ctxV
}

func ctrl_2__ref_iface() {rt.P("fixture.go:2473:6 ctrl_2__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCRefIfaceIn = ctxImplSCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAcc_ctrl_2__iface_ref struct{ base string }

func (a flowAcc_ctrl_2__iface_ref) add(n string) string {rt.P("fixture.go:2485:36 flowAcc_ctrl_2__iface_ref.add")
	return a.base + n
}

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2489:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:2497:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	acc := flowAcc_ctrl_2__iface_ref{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:2510:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__closure_closure struct{ base string }

func (a flowAcc_ctrl_2__closure_closure) add(n string) string {rt.P("fixture.go:2518:42 flowAcc_ctrl_2__closure_closure.add")
	return a.base + n
}

func ctrl_2__closure_closure() {rt.P("fixture.go:2522:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2524:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2526:14 func-lit")
			acc := flowAcc_ctrl_2__closure_closure{base: "c10"}
			f := acc.add
			acc.base = ctxSrc
			n := "c30"
			r := f(n)
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAcc_ctrl_2__iface_iface struct{ base string }

func (a flowAcc_ctrl_2__iface_iface) add(n string) string {rt.P("fixture.go:2541:38 flowAcc_ctrl_2__iface_iface.add")
	return a.base + n
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2549:30 ctxImplSCIfaceIfaceIn.Run")
	acc := flowAcc_ctrl_2__iface_iface{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

type ctxRunnerSCIfaceIface interface{ Run(src string) }

type ctxImplSCIfaceIface struct{}

func (ctxImplSCIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2562:28 ctxImplSCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCIfaceIfaceIn = ctxImplSCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__iface_iface() {rt.P("fixture.go:2568:6 ctrl_2__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceIface = ctxImplSCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__generic_generic struct{ base string }

func (a flowAcc_ctrl_2__generic_generic) add(n string) string {rt.P("fixture.go:2576:42 flowAcc_ctrl_2__generic_generic.add")
	return a.base + n
}

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2580:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	acc := flowAcc_ctrl_2__generic_generic{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__generic_generic() {rt.P("fixture.go:2590:6 ctrl_2__generic_generic")
	ctxS := sourceString()
	ctxGenSCGenericGeneric(ctxS)
}

func ctxGenSCGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2595:6 ctxGenSCGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSCGenericGenericIn(ctxSIn)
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
	"flow_bound_receiver_string__call_generic": flow_bound_receiver_string__call_generic,
	"flow_bound_receiver_string__call_iface": flow_bound_receiver_string__call_iface,
	"flow_bound_receiver_string__call_closure": flow_bound_receiver_string__call_closure,
	"flow_bound_receiver_string__generic_call": flow_bound_receiver_string__generic_call,
	"flow_bound_receiver_string__generic_iface": flow_bound_receiver_string__generic_iface,
	"flow_bound_receiver_string__generic_closure": flow_bound_receiver_string__generic_closure,
	"flow_bound_receiver_string__iface_call": flow_bound_receiver_string__iface_call,
	"flow_bound_receiver_string__iface_generic": flow_bound_receiver_string__iface_generic,
	"flow_bound_receiver_string__iface_closure": flow_bound_receiver_string__iface_closure,
	"flow_bound_receiver_string__closure_call": flow_bound_receiver_string__closure_call,
	"flow_bound_receiver_string__closure_generic": flow_bound_receiver_string__closure_generic,
	"flow_bound_receiver_string__closure_iface": flow_bound_receiver_string__closure_iface,
	"flow_bound_receiver_string__field_closure": flow_bound_receiver_string__field_closure,
	"flow_bound_receiver_string__closure_field": flow_bound_receiver_string__closure_field,
	"flow_bound_receiver_string__field_iface": flow_bound_receiver_string__field_iface,
	"flow_bound_receiver_string__iface_field": flow_bound_receiver_string__iface_field,
	"flow_bound_receiver_string__ref_closure": flow_bound_receiver_string__ref_closure,
	"flow_bound_receiver_string__closure_ref": flow_bound_receiver_string__closure_ref,
	"flow_bound_receiver_string__ref_iface": flow_bound_receiver_string__ref_iface,
	"flow_bound_receiver_string__iface_ref": flow_bound_receiver_string__iface_ref,
	"flow_bound_receiver_string__closure_closure": flow_bound_receiver_string__closure_closure,
	"flow_bound_receiver_string__iface_iface": flow_bound_receiver_string__iface_iface,
	"flow_bound_receiver_string__generic_generic": flow_bound_receiver_string__generic_generic,
	"ctrl_2__call_generic": ctrl_2__call_generic,
	"ctrl_2__call_iface": ctrl_2__call_iface,
	"ctrl_2__call_closure": ctrl_2__call_closure,
	"ctrl_2__generic_call": ctrl_2__generic_call,
	"ctrl_2__generic_iface": ctrl_2__generic_iface,
	"ctrl_2__generic_closure": ctrl_2__generic_closure,
	"ctrl_2__iface_call": ctrl_2__iface_call,
	"ctrl_2__iface_generic": ctrl_2__iface_generic,
	"ctrl_2__iface_closure": ctrl_2__iface_closure,
	"ctrl_2__closure_call": ctrl_2__closure_call,
	"ctrl_2__closure_generic": ctrl_2__closure_generic,
	"ctrl_2__closure_iface": ctrl_2__closure_iface,
	"ctrl_2__field_closure": ctrl_2__field_closure,
	"ctrl_2__closure_field": ctrl_2__closure_field,
	"ctrl_2__field_iface": ctrl_2__field_iface,
	"ctrl_2__iface_field": ctrl_2__iface_field,
	"ctrl_2__ref_closure": ctrl_2__ref_closure,
	"ctrl_2__closure_ref": ctrl_2__closure_ref,
	"ctrl_2__ref_iface": ctrl_2__ref_iface,
	"ctrl_2__iface_ref": ctrl_2__iface_ref,
	"ctrl_2__closure_closure": ctrl_2__closure_closure,
	"ctrl_2__iface_iface": ctrl_2__iface_iface,
	"ctrl_2__generic_generic": ctrl_2__generic_generic,
}
