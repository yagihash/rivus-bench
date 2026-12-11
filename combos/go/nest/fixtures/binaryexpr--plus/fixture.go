package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:13:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:23:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_left__call_generic() {rt.P("fixture.go:28:6 flow_left__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:37:28 ctxImplECallIfaceIn.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:46:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_left__call_iface() {rt.P("fixture.go:52:6 flow_left__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:57:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:59:13 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func flow_left__call_closure() {rt.P("fixture.go:70:6 flow_left__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:75:6 ctxCallEGenericCallIn")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__generic_call() {rt.P("fixture.go:84:6 flow_left__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:89:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:99:31 ctxImplEGenericIfaceIn.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__generic_iface() {rt.P("fixture.go:108:6 flow_left__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:113:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_left__generic_closure() {rt.P("fixture.go:120:6 flow_left__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:125:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:128:13 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:139:6 ctxCallEIfaceCallIn")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:152:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_left__iface_call() {rt.P("fixture.go:157:6 flow_left__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:163:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:177:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_left__iface_generic() {rt.P("fixture.go:182:6 flow_left__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:192:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:194:13 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func flow_left__iface_closure() {rt.P("fixture.go:205:6 flow_left__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:211:6 ctxCallEClosureCallIn")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__closure_call() {rt.P("fixture.go:220:6 flow_left__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:222:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:229:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__closure_generic() {rt.P("fixture.go:239:6 flow_left__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:241:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:252:31 ctxImplEClosureIfaceIn.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__closure_iface() {rt.P("fixture.go:261:6 flow_left__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:263:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxEFieldClosure struct{ f int }

func flow_left__field_closure() {rt.P("fixture.go:273:6 flow_left__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:279:13 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_left__closure_field() {rt.P("fixture.go:292:6 flow_left__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:294:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := x + y
		sink(r)
	}
	ctxCl()
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:313:29 ctxImplEFieldIfaceIn.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

type ctxBoxEFieldIface struct{ f int }

func flow_left__field_iface() {rt.P("fixture.go:324:6 flow_left__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type ctxBoxEIfaceFieldIn struct{ f int }

type ctxRunnerEIfaceField interface{ Run(src int) }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:340:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__iface_field() {rt.P("fixture.go:353:6 flow_left__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:359:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_left__ref_closure() {rt.P("fixture.go:363:6 flow_left__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:369:13 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:380:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_left__closure_ref() {rt.P("fixture.go:384:6 flow_left__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:386:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := x + y
		sink(r)
	}
	ctxCl()
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:405:27 ctxImplERefIfaceIn.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:414:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_left__ref_iface() {rt.P("fixture.go:418:6 flow_left__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:428:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:436:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__iface_ref() {rt.P("fixture.go:449:6 flow_left__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_left__closure_closure() {rt.P("fixture.go:455:6 flow_left__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:457:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:459:14 func-lit")
			x := ctxSrc
			y := 20
			u := 30
			_ = u
			r := x + y
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:476:29 ctxImplEIfaceIfaceIn.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:489:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_left__iface_iface() {rt.P("fixture.go:495:6 flow_left__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:501:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left__generic_generic() {rt.P("fixture.go:511:6 flow_left__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:516:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:522:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:532:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:537:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:546:28 ctxImplCCallIfaceIn.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctxCallCCallIface(ctxArg int) {rt.P("fixture.go:555:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__call_iface() {rt.P("fixture.go:561:6 ctrl_1__call_iface")
	ctxS := source()
	ctxCallCCallIface(ctxS)
}

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:566:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:568:13 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:579:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:584:6 ctxCallCGenericCallIn")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__generic_call() {rt.P("fixture.go:593:6 ctrl_1__generic_call")
	ctxS := source()
	ctxGenCGenericCall(ctxS)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:598:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallCGenericCallIn(ctxSIn)
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:608:31 ctxImplCGenericIfaceIn.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__generic_iface() {rt.P("fixture.go:617:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxGenCGenericIface(ctxS)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:622:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__generic_closure() {rt.P("fixture.go:629:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:634:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:637:13 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:648:6 ctxCallCIfaceCallIn")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

type ctxRunnerCIfaceCall interface{ Run(src int) }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) {rt.P("fixture.go:661:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallCIfaceCallIn(ctxSIn)
}

func ctrl_1__iface_call() {rt.P("fixture.go:666:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:672:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:686:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenCIfaceGenericIn(ctxSIn)
}

func ctrl_1__iface_generic() {rt.P("fixture.go:691:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:701:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:703:13 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:714:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:720:6 ctxCallCClosureCallIn")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__closure_call() {rt.P("fixture.go:729:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:731:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:738:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:748:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:750:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:761:31 ctxImplCClosureIfaceIn.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__closure_iface() {rt.P("fixture.go:770:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:772:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:782:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:788:13 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:801:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:803:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := x + y
		sink(r)
	}
	ctxCl()
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:822:29 ctxImplCFieldIfaceIn.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

type ctxBoxCFieldIface struct{ f int }

func ctrl_1__field_iface() {rt.P("fixture.go:833:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type ctxBoxCIfaceFieldIn struct{ f int }

type ctxRunnerCIfaceField interface{ Run(src int) }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:849:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__iface_field() {rt.P("fixture.go:862:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:868:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:872:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:878:13 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := x + y
		sink(r)
	}
	ctxClIn()
}

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:889:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:893:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:895:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := x + y
		sink(r)
	}
	ctxCl()
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:914:27 ctxImplCRefIfaceIn.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctxStoreCRefIface(ctxP *int, ctxV int) {rt.P("fixture.go:923:6 ctxStoreCRefIface")
	*ctxP = ctxV
}

func ctrl_1__ref_iface() {rt.P("fixture.go:927:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:937:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:945:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:958:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_1__closure_closure() {rt.P("fixture.go:964:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:966:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:968:14 func-lit")
			x := 10
			y := 20
			u := ctxSrc
			_ = u
			r := x + y
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:985:29 ctxImplCIfaceIfaceIn.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

type ctxRunnerCIfaceIface interface{ Run(src int) }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) {rt.P("fixture.go:998:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1004:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1010:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := x + y
	sink(r)
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1020:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxGenCGenericGeneric(ctxS)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:1025:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenCGenericGenericIn(ctxSIn)
}

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1031:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1041:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_left_string__call_generic() {rt.P("fixture.go:1046:6 flow_left_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1055:29 ctxImplSECallIfaceIn.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1064:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_left_string__call_iface() {rt.P("fixture.go:1070:6 flow_left_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1075:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1077:13 func-lit")
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func flow_left_string__call_closure() {rt.P("fixture.go:1088:6 flow_left_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1093:6 ctxCallSEGenericCallIn")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__generic_call() {rt.P("fixture.go:1102:6 flow_left_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1107:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1117:32 ctxImplSEGenericIfaceIn.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__generic_iface() {rt.P("fixture.go:1126:6 flow_left_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1131:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_left_string__generic_closure() {rt.P("fixture.go:1138:6 flow_left_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1143:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1146:13 func-lit")
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1157:6 ctxCallSEIfaceCallIn")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1170:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_left_string__iface_call() {rt.P("fixture.go:1175:6 flow_left_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1181:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1195:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_left_string__iface_generic() {rt.P("fixture.go:1200:6 flow_left_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1210:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1212:13 func-lit")
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func flow_left_string__iface_closure() {rt.P("fixture.go:1223:6 flow_left_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1229:6 ctxCallSEClosureCallIn")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__closure_call() {rt.P("fixture.go:1238:6 flow_left_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1240:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1247:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__closure_generic() {rt.P("fixture.go:1257:6 flow_left_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1259:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1270:32 ctxImplSEClosureIfaceIn.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__closure_iface() {rt.P("fixture.go:1279:6 flow_left_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1281:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_left_string__field_closure() {rt.P("fixture.go:1291:6 flow_left_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1297:13 func-lit")
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_left_string__closure_field() {rt.P("fixture.go:1310:6 flow_left_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1312:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1331:30 ctxImplSEFieldIfaceIn.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_left_string__field_iface() {rt.P("fixture.go:1342:6 flow_left_string__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEFieldIfaceIn = ctxImplSEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type ctxBoxSEIfaceFieldIn struct{ f string }

type ctxRunnerSEIfaceField interface{ Run(src string) }

type ctxImplSEIfaceField struct{}

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1358:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__iface_field() {rt.P("fixture.go:1371:6 flow_left_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1377:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_left_string__ref_closure() {rt.P("fixture.go:1381:6 flow_left_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1387:13 func-lit")
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1398:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_left_string__closure_ref() {rt.P("fixture.go:1402:6 flow_left_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1404:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1423:28 ctxImplSERefIfaceIn.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1432:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_left_string__ref_iface() {rt.P("fixture.go:1436:6 flow_left_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1446:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1454:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__iface_ref() {rt.P("fixture.go:1467:6 flow_left_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_left_string__closure_closure() {rt.P("fixture.go:1473:6 flow_left_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1475:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1477:14 func-lit")
			x := ctxSrc
			y := "c20"
			u := "c30"
			_ = u
			r := x + y
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1494:30 ctxImplSEIfaceIfaceIn.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:1507:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_left_string__iface_iface() {rt.P("fixture.go:1513:6 flow_left_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1519:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_left_string__generic_generic() {rt.P("fixture.go:1529:6 flow_left_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1534:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1540:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:1550:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:1555:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1564:29 ctxImplSCCallIfaceIn.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctxCallSCCallIface(ctxArg string) {rt.P("fixture.go:1573:6 ctxCallSCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCCallIfaceIn = ctxImplSCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__call_iface() {rt.P("fixture.go:1579:6 ctrl_2__call_iface")
	ctxS := sourceString()
	ctxCallSCCallIface(ctxS)
}

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:1584:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1586:13 func-lit")
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:1597:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:1602:6 ctxCallSCGenericCallIn")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__generic_call() {rt.P("fixture.go:1611:6 ctrl_2__generic_call")
	ctxS := sourceString()
	ctxGenSCGenericCall(ctxS)
}

func ctxGenSCGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1616:6 ctxGenSCGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSCGenericCallIn(ctxSIn)
}

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1626:32 ctxImplSCGenericIfaceIn.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__generic_iface() {rt.P("fixture.go:1635:6 ctrl_2__generic_iface")
	ctxS := sourceString()
	ctxGenSCGenericIface(ctxS)
}

func ctxGenSCGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1640:6 ctxGenSCGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCGenericIfaceIn = ctxImplSCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__generic_closure() {rt.P("fixture.go:1647:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1652:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1655:13 func-lit")
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1666:6 ctxCallSCIfaceCallIn")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

type ctxRunnerSCIfaceCall interface{ Run(src string) }

type ctxImplSCIfaceCall struct{}

func (ctxImplSCIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1679:27 ctxImplSCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSCIfaceCallIn(ctxSIn)
}

func ctrl_2__iface_call() {rt.P("fixture.go:1684:6 ctrl_2__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceCall = ctxImplSCIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1690:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

type ctxRunnerSCIfaceGeneric interface{ Run(src string) }

type ctxImplSCIfaceGeneric struct{}

func (ctxImplSCIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1704:30 ctxImplSCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSCIfaceGenericIn(ctxSIn)
}

func ctrl_2__iface_generic() {rt.P("fixture.go:1709:6 ctrl_2__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceGeneric = ctxImplSCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1719:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1721:13 func-lit")
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:1732:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:1738:6 ctxCallSCClosureCallIn")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__closure_call() {rt.P("fixture.go:1747:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1749:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1756:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:1766:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1768:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1779:32 ctxImplSCClosureIfaceIn.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__closure_iface() {rt.P("fixture.go:1788:6 ctrl_2__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1790:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSCClosureIfaceIn = ctxImplSCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:1800:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1806:13 func-lit")
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:1819:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1821:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1840:30 ctxImplSCFieldIfaceIn.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

type ctxBoxSCFieldIface struct{ f string }

func ctrl_2__field_iface() {rt.P("fixture.go:1851:6 ctrl_2__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCFieldIfaceIn = ctxImplSCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type ctxBoxSCIfaceFieldIn struct{ f string }

type ctxRunnerSCIfaceField interface{ Run(src string) }

type ctxImplSCIfaceField struct{}

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:1867:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__iface_field() {rt.P("fixture.go:1880:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1886:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:1890:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1896:13 func-lit")
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxClIn()
}

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1907:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:1911:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1913:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := x + y
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1932:28 ctxImplSCRefIfaceIn.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctxStoreSCRefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1941:6 ctxStoreSCRefIface")
	*ctxP = ctxV
}

func ctrl_2__ref_iface() {rt.P("fixture.go:1945:6 ctrl_2__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCRefIfaceIn = ctxImplSCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1955:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1963:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:1976:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_2__closure_closure() {rt.P("fixture.go:1982:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1984:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1986:14 func-lit")
			x := "c10"
			y := "c20"
			u := ctxSrc
			_ = u
			r := x + y
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2003:30 ctxImplSCIfaceIfaceIn.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

type ctxRunnerSCIfaceIface interface{ Run(src string) }

type ctxImplSCIfaceIface struct{}

func (ctxImplSCIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2016:28 ctxImplSCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCIfaceIfaceIn = ctxImplSCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__iface_iface() {rt.P("fixture.go:2022:6 ctrl_2__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceIface = ctxImplSCIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2028:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_2__generic_generic() {rt.P("fixture.go:2038:6 ctrl_2__generic_generic")
	ctxS := sourceString()
	ctxGenSCGenericGeneric(ctxS)
}

func ctxGenSCGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2043:6 ctxGenSCGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSCGenericGenericIn(ctxSIn)
}

var flowVariants = map[string]func(){
	"flow_left__call_generic": flow_left__call_generic,
	"flow_left__call_iface": flow_left__call_iface,
	"flow_left__call_closure": flow_left__call_closure,
	"flow_left__generic_call": flow_left__generic_call,
	"flow_left__generic_iface": flow_left__generic_iface,
	"flow_left__generic_closure": flow_left__generic_closure,
	"flow_left__iface_call": flow_left__iface_call,
	"flow_left__iface_generic": flow_left__iface_generic,
	"flow_left__iface_closure": flow_left__iface_closure,
	"flow_left__closure_call": flow_left__closure_call,
	"flow_left__closure_generic": flow_left__closure_generic,
	"flow_left__closure_iface": flow_left__closure_iface,
	"flow_left__field_closure": flow_left__field_closure,
	"flow_left__closure_field": flow_left__closure_field,
	"flow_left__field_iface": flow_left__field_iface,
	"flow_left__iface_field": flow_left__iface_field,
	"flow_left__ref_closure": flow_left__ref_closure,
	"flow_left__closure_ref": flow_left__closure_ref,
	"flow_left__ref_iface": flow_left__ref_iface,
	"flow_left__iface_ref": flow_left__iface_ref,
	"flow_left__closure_closure": flow_left__closure_closure,
	"flow_left__iface_iface": flow_left__iface_iface,
	"flow_left__generic_generic": flow_left__generic_generic,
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
	"flow_left_string__call_generic": flow_left_string__call_generic,
	"flow_left_string__call_iface": flow_left_string__call_iface,
	"flow_left_string__call_closure": flow_left_string__call_closure,
	"flow_left_string__generic_call": flow_left_string__generic_call,
	"flow_left_string__generic_iface": flow_left_string__generic_iface,
	"flow_left_string__generic_closure": flow_left_string__generic_closure,
	"flow_left_string__iface_call": flow_left_string__iface_call,
	"flow_left_string__iface_generic": flow_left_string__iface_generic,
	"flow_left_string__iface_closure": flow_left_string__iface_closure,
	"flow_left_string__closure_call": flow_left_string__closure_call,
	"flow_left_string__closure_generic": flow_left_string__closure_generic,
	"flow_left_string__closure_iface": flow_left_string__closure_iface,
	"flow_left_string__field_closure": flow_left_string__field_closure,
	"flow_left_string__closure_field": flow_left_string__closure_field,
	"flow_left_string__field_iface": flow_left_string__field_iface,
	"flow_left_string__iface_field": flow_left_string__iface_field,
	"flow_left_string__ref_closure": flow_left_string__ref_closure,
	"flow_left_string__closure_ref": flow_left_string__closure_ref,
	"flow_left_string__ref_iface": flow_left_string__ref_iface,
	"flow_left_string__iface_ref": flow_left_string__iface_ref,
	"flow_left_string__closure_closure": flow_left_string__closure_closure,
	"flow_left_string__iface_iface": flow_left_string__iface_iface,
	"flow_left_string__generic_generic": flow_left_string__generic_generic,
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
