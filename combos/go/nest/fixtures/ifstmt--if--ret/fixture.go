package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:13:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func ctxCallECallGeneric(ctxArg int) int {rt.P("fixture.go:25:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenECallGenericIn(ctxSIn)
	return ctxRIn
}

func flow_if_then__call_generic() {rt.P("fixture.go:31:6 flow_if_then__call_generic")
	ctxS := source()
	ctxR := ctxCallECallGeneric(ctxS)
	sink(ctxR)
}

type ctxRunnerECallIfaceIn interface{ Run(src int) int }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:41:28 ctxImplECallIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func ctxCallECallIface(ctxArg int) int {rt.P("fixture.go:52:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_if_then__call_iface() {rt.P("fixture.go:59:6 flow_if_then__call_iface")
	ctxS := source()
	ctxR := ctxCallECallIface(ctxS)
	sink(ctxR)
}

func ctxCallECallClosure(ctxArg int) int {rt.P("fixture.go:65:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:67:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		return x
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_if_then__call_closure() {rt.P("fixture.go:81:6 flow_if_then__call_closure")
	ctxS := source()
	ctxR := ctxCallECallClosure(ctxS)
	sink(ctxR)
}

func ctxCallEGenericCallIn(ctxSrc int) int {rt.P("fixture.go:87:6 ctxCallEGenericCallIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__generic_call() {rt.P("fixture.go:98:6 flow_if_then__generic_call")
	ctxS := source()
	ctxR := ctxGenEGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:104:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallEGenericCallIn(ctxSIn)
	return ctxRIn
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) int }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:115:31 ctxImplEGenericIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__generic_iface() {rt.P("fixture.go:126:6 flow_if_then__generic_iface")
	ctxS := source()
	ctxR := ctxGenEGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:132:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_if_then__generic_closure() {rt.P("fixture.go:140:6 flow_if_then__generic_closure")
	ctxS := source()
	ctxR := ctxGenEGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:146:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:149:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		return x
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctxCallEIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:163:6 ctxCallEIfaceCallIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

type ctxRunnerEIfaceCall interface{ Run(src int) int }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:178:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallEIfaceCallIn(ctxSIn)
	return ctxRIn
}

func flow_if_then__iface_call() {rt.P("fixture.go:184:6 flow_if_then__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:191:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) int }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:207:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenEIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func flow_if_then__iface_generic() {rt.P("fixture.go:213:6 flow_if_then__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxRunnerEIfaceClosure interface{ Run(src int) int }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:224:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:226:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		return x
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_if_then__iface_closure() {rt.P("fixture.go:240:6 flow_if_then__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxCallEClosureCallIn(ctxSrc int) int {rt.P("fixture.go:247:6 ctxCallEClosureCallIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__closure_call() {rt.P("fixture.go:258:6 flow_if_then__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:260:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallEClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:269:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__closure_generic() {rt.P("fixture.go:281:6 flow_if_then__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:283:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenEClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) int }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:296:31 ctxImplEClosureIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__closure_iface() {rt.P("fixture.go:307:6 flow_if_then__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:309:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxBoxEFieldClosure struct{ f int }

func (ctxB *ctxBoxEFieldClosure) Run(ctxArg int) {rt.P("fixture.go:321:34 ctxBoxEFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:323:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		return x
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func flow_if_then__field_closure() {rt.P("fixture.go:337:6 flow_if_then__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxEClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxEClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:347:38 ctxBoxEClosureFieldIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	ctxBIn.f = x
}

func flow_if_then__closure_field() {rt.P("fixture.go:358:6 flow_if_then__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:360:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) int }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:375:29 ctxImplEFieldIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

type ctxBoxEFieldIface struct{ f int }

func (ctxB *ctxBoxEFieldIface) Run(ctxArg int) {rt.P("fixture.go:388:32 ctxBoxEFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func flow_if_then__field_iface() {rt.P("fixture.go:395:6 flow_if_then__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxEIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxEIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:405:36 ctxBoxEIfaceFieldIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	ctxBIn.f = x
}

type ctxRunnerEIfaceField interface{ Run(src int) int }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) int {rt.P("fixture.go:420:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func flow_if_then__iface_field() {rt.P("fixture.go:428:6 flow_if_then__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxOutERefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:435:6 ctxOutERefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:437:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		return x
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func flow_if_then__ref_closure() {rt.P("fixture.go:451:6 flow_if_then__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutERefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutEClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:459:6 ctxOutEClosureRefIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	*ctxOIn = x
}

func flow_if_then__closure_ref() {rt.P("fixture.go:470:6 flow_if_then__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:472:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutEClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerERefIfaceIn interface{ Run(src int) int }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:487:27 ctxImplERefIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func ctxOutERefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:498:6 ctxOutERefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func flow_if_then__ref_iface() {rt.P("fixture.go:505:6 flow_if_then__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutERefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutEIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:513:6 ctxOutEIfaceRefIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	*ctxOIn = x
}

type ctxRunnerEIfaceRef interface{ Run(src int) int }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:528:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutEIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func flow_if_then__iface_ref() {rt.P("fixture.go:536:6 flow_if_then__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_if_then__closure_closure() {rt.P("fixture.go:543:6 flow_if_then__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:545:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:547:14 func-lit")
			x := 10
			c := 30
			u := 40
			_ = u
			if c >= 0 && rt.D() {
				x = ctxSrc
			}
			return x
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) int }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:568:29 ctxImplEIfaceIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

type ctxRunnerEIfaceIface interface{ Run(src int) int }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:583:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_if_then__iface_iface() {rt.P("fixture.go:590:6 flow_if_then__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:597:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__generic_generic() {rt.P("fixture.go:609:6 flow_if_then__generic_generic")
	ctxS := source()
	ctxR := ctxGenEGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:615:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenEGenericGenericIn(ctxSIn)
	return ctxRIn
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:622:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctxCallCCallGeneric(ctxArg int) int {rt.P("fixture.go:634:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCCallGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__call_generic() {rt.P("fixture.go:640:6 ctrl_1__call_generic")
	ctxS := source()
	ctxR := ctxCallCCallGeneric(ctxS)
	sink(ctxR)
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) int }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:650:28 ctxImplCCallIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctxCallCCallIface(ctxArg int) int {rt.P("fixture.go:661:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__call_iface() {rt.P("fixture.go:668:6 ctrl_1__call_iface")
	ctxS := source()
	ctxR := ctxCallCCallIface(ctxS)
	sink(ctxR)
}

func ctxCallCCallClosure(ctxArg int) int {rt.P("fixture.go:674:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:676:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__call_closure() {rt.P("fixture.go:690:6 ctrl_1__call_closure")
	ctxS := source()
	ctxR := ctxCallCCallClosure(ctxS)
	sink(ctxR)
}

func ctxCallCGenericCallIn(ctxSrc int) int {rt.P("fixture.go:696:6 ctxCallCGenericCallIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__generic_call() {rt.P("fixture.go:707:6 ctrl_1__generic_call")
	ctxS := source()
	ctxR := ctxGenCGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:713:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallCGenericCallIn(ctxSIn)
	return ctxRIn
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) int }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:724:31 ctxImplCGenericIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__generic_iface() {rt.P("fixture.go:735:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxR := ctxGenCGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:741:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__generic_closure() {rt.P("fixture.go:749:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxR := ctxGenCGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:755:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:758:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctxCallCIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:772:6 ctxCallCIfaceCallIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

type ctxRunnerCIfaceCall interface{ Run(src int) int }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:787:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallCIfaceCallIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_call() {rt.P("fixture.go:793:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:800:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) int }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:816:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_generic() {rt.P("fixture.go:822:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxRunnerCIfaceClosure interface{ Run(src int) int }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:833:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:835:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__iface_closure() {rt.P("fixture.go:849:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxCallCClosureCallIn(ctxSrc int) int {rt.P("fixture.go:856:6 ctxCallCClosureCallIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__closure_call() {rt.P("fixture.go:867:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:869:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallCClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:878:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__closure_generic() {rt.P("fixture.go:890:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:892:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenCClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) int }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:905:31 ctxImplCClosureIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__closure_iface() {rt.P("fixture.go:916:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:918:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxBoxCFieldClosure struct{ f int }

func (ctxB *ctxBoxCFieldClosure) Run(ctxArg int) {rt.P("fixture.go:930:34 ctxBoxCFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:932:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func ctrl_1__field_closure() {rt.P("fixture.go:946:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxCClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxCClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:956:38 ctxBoxCClosureFieldIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	ctxBIn.f = x
}

func ctrl_1__closure_field() {rt.P("fixture.go:967:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:969:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) int }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:984:29 ctxImplCFieldIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

type ctxBoxCFieldIface struct{ f int }

func (ctxB *ctxBoxCFieldIface) Run(ctxArg int) {rt.P("fixture.go:997:32 ctxBoxCFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func ctrl_1__field_iface() {rt.P("fixture.go:1004:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxCIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxCIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1014:36 ctxBoxCIfaceFieldIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	ctxBIn.f = x
}

type ctxRunnerCIfaceField interface{ Run(src int) int }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) int {rt.P("fixture.go:1029:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func ctrl_1__iface_field() {rt.P("fixture.go:1037:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxOutCRefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:1044:6 ctxOutCRefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1046:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1060:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutCClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1068:6 ctxOutCClosureRefIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	*ctxOIn = x
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1079:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1081:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutCClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) int }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1096:27 ctxImplCRefIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctxOutCRefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:1107:6 ctxOutCRefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1114:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutCIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1122:6 ctxOutCIfaceRefIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	*ctxOIn = x
}

type ctxRunnerCIfaceRef interface{ Run(src int) int }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:1137:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutCIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1145:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1152:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1154:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:1156:14 func-lit")
			x := 10
			c := 30
			u := ctxSrc
			_ = u
			if c >= 0 && rt.D() {
				x = 20
			}
			return x
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) int }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1177:29 ctxImplCIfaceIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

type ctxRunnerCIfaceIface interface{ Run(src int) int }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:1192:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1199:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1206:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1218:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxR := ctxGenCGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1224:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenCGenericGenericIn(ctxSIn)
	return ctxRIn
}

var flowVariants = map[string]func(){
	"flow_if_then__call_generic": flow_if_then__call_generic,
	"flow_if_then__call_iface": flow_if_then__call_iface,
	"flow_if_then__call_closure": flow_if_then__call_closure,
	"flow_if_then__generic_call": flow_if_then__generic_call,
	"flow_if_then__generic_iface": flow_if_then__generic_iface,
	"flow_if_then__generic_closure": flow_if_then__generic_closure,
	"flow_if_then__iface_call": flow_if_then__iface_call,
	"flow_if_then__iface_generic": flow_if_then__iface_generic,
	"flow_if_then__iface_closure": flow_if_then__iface_closure,
	"flow_if_then__closure_call": flow_if_then__closure_call,
	"flow_if_then__closure_generic": flow_if_then__closure_generic,
	"flow_if_then__closure_iface": flow_if_then__closure_iface,
	"flow_if_then__field_closure": flow_if_then__field_closure,
	"flow_if_then__closure_field": flow_if_then__closure_field,
	"flow_if_then__field_iface": flow_if_then__field_iface,
	"flow_if_then__iface_field": flow_if_then__iface_field,
	"flow_if_then__ref_closure": flow_if_then__ref_closure,
	"flow_if_then__closure_ref": flow_if_then__closure_ref,
	"flow_if_then__ref_iface": flow_if_then__ref_iface,
	"flow_if_then__iface_ref": flow_if_then__iface_ref,
	"flow_if_then__closure_closure": flow_if_then__closure_closure,
	"flow_if_then__iface_iface": flow_if_then__iface_iface,
	"flow_if_then__generic_generic": flow_if_then__generic_generic,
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
