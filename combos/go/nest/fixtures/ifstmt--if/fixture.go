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
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:25:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_if_then__call_generic() {rt.P("fixture.go:30:6 flow_if_then__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:39:28 ctxImplECallIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:50:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_if_then__call_iface() {rt.P("fixture.go:56:6 flow_if_then__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:61:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:63:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxClIn()
}

func flow_if_then__call_closure() {rt.P("fixture.go:76:6 flow_if_then__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:81:6 ctxCallEGenericCallIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__generic_call() {rt.P("fixture.go:92:6 flow_if_then__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:97:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:107:31 ctxImplEGenericIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__generic_iface() {rt.P("fixture.go:118:6 flow_if_then__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:123:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_if_then__generic_closure() {rt.P("fixture.go:130:6 flow_if_then__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:135:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:138:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxClIn()
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:151:6 ctxCallEIfaceCallIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:166:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_if_then__iface_call() {rt.P("fixture.go:171:6 flow_if_then__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:177:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:193:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_if_then__iface_generic() {rt.P("fixture.go:198:6 flow_if_then__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:208:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:210:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxClIn()
}

func flow_if_then__iface_closure() {rt.P("fixture.go:223:6 flow_if_then__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:229:6 ctxCallEClosureCallIn")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__closure_call() {rt.P("fixture.go:240:6 flow_if_then__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:242:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:249:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__closure_generic() {rt.P("fixture.go:261:6 flow_if_then__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:263:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:274:31 ctxImplEClosureIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__closure_iface() {rt.P("fixture.go:285:6 flow_if_then__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:287:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxEFieldClosure struct{ f int }

func flow_if_then__field_closure() {rt.P("fixture.go:297:6 flow_if_then__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:303:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxClIn()
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_if_then__closure_field() {rt.P("fixture.go:318:6 flow_if_then__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:320:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:341:29 ctxImplEFieldIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

type ctxBoxEFieldIface struct{ f int }

func flow_if_then__field_iface() {rt.P("fixture.go:354:6 flow_if_then__field_iface")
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

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:370:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__iface_field() {rt.P("fixture.go:385:6 flow_if_then__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:391:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_if_then__ref_closure() {rt.P("fixture.go:395:6 flow_if_then__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:401:13 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxClIn()
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:414:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_if_then__closure_ref() {rt.P("fixture.go:418:6 flow_if_then__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:420:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:441:27 ctxImplERefIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:452:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_if_then__ref_iface() {rt.P("fixture.go:456:6 flow_if_then__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:466:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:474:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__iface_ref() {rt.P("fixture.go:489:6 flow_if_then__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_if_then__closure_closure() {rt.P("fixture.go:495:6 flow_if_then__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:497:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:499:14 func-lit")
			x := 10
			c := 30
			u := 40
			_ = u
			if c >= 0 && rt.D() {
				x = ctxSrc
			}
			sink(x)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:518:29 ctxImplEIfaceIfaceIn.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:533:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_if_then__iface_iface() {rt.P("fixture.go:539:6 flow_if_then__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:545:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_if_then__generic_generic() {rt.P("fixture.go:557:6 flow_if_then__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:562:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:568:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:580:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:585:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:594:28 ctxImplCCallIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctxCallCCallIface(ctxArg int) {rt.P("fixture.go:605:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__call_iface() {rt.P("fixture.go:611:6 ctrl_1__call_iface")
	ctxS := source()
	ctxCallCCallIface(ctxS)
}

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:616:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:618:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:631:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:636:6 ctxCallCGenericCallIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__generic_call() {rt.P("fixture.go:647:6 ctrl_1__generic_call")
	ctxS := source()
	ctxGenCGenericCall(ctxS)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:652:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallCGenericCallIn(ctxSIn)
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:662:31 ctxImplCGenericIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__generic_iface() {rt.P("fixture.go:673:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxGenCGenericIface(ctxS)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:678:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__generic_closure() {rt.P("fixture.go:685:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:690:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:693:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxClIn()
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:706:6 ctxCallCIfaceCallIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

type ctxRunnerCIfaceCall interface{ Run(src int) }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) {rt.P("fixture.go:721:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallCIfaceCallIn(ctxSIn)
}

func ctrl_1__iface_call() {rt.P("fixture.go:726:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:732:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:748:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenCIfaceGenericIn(ctxSIn)
}

func ctrl_1__iface_generic() {rt.P("fixture.go:753:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:763:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:765:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:778:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:784:6 ctxCallCClosureCallIn")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__closure_call() {rt.P("fixture.go:795:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:797:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:804:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:816:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:818:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:829:31 ctxImplCClosureIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__closure_iface() {rt.P("fixture.go:840:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:842:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:852:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:858:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxClIn()
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:873:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:875:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:896:29 ctxImplCFieldIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

type ctxBoxCFieldIface struct{ f int }

func ctrl_1__field_iface() {rt.P("fixture.go:909:6 ctrl_1__field_iface")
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

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:925:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__iface_field() {rt.P("fixture.go:940:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:946:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:950:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:956:13 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxClIn()
}

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:969:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:973:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:975:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:996:27 ctxImplCRefIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctxStoreCRefIface(ctxP *int, ctxV int) {rt.P("fixture.go:1007:6 ctxStoreCRefIface")
	*ctxP = ctxV
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1011:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1021:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:1029:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1044:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1050:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1052:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1054:14 func-lit")
			x := 10
			c := 30
			u := ctxSrc
			_ = u
			if c >= 0 && rt.D() {
				x = 20
			}
			sink(x)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1073:29 ctxImplCIfaceIfaceIn.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

type ctxRunnerCIfaceIface interface{ Run(src int) }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) {rt.P("fixture.go:1088:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1094:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1100:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1112:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxGenCGenericGeneric(ctxS)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:1117:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenCGenericGenericIn(ctxSIn)
}

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1123:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1135:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_if_then_string__call_generic() {rt.P("fixture.go:1140:6 flow_if_then_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1149:29 ctxImplSECallIfaceIn.Run")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1160:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_if_then_string__call_iface() {rt.P("fixture.go:1166:6 flow_if_then_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1171:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1173:13 func-lit")
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxClIn()
}

func flow_if_then_string__call_closure() {rt.P("fixture.go:1186:6 flow_if_then_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1191:6 ctxCallSEGenericCallIn")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__generic_call() {rt.P("fixture.go:1202:6 flow_if_then_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1207:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1217:32 ctxImplSEGenericIfaceIn.Run")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__generic_iface() {rt.P("fixture.go:1228:6 flow_if_then_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1233:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_if_then_string__generic_closure() {rt.P("fixture.go:1240:6 flow_if_then_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1245:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1248:13 func-lit")
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxClIn()
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1261:6 ctxCallSEIfaceCallIn")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1276:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_if_then_string__iface_call() {rt.P("fixture.go:1281:6 flow_if_then_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1287:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1303:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_if_then_string__iface_generic() {rt.P("fixture.go:1308:6 flow_if_then_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1318:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1320:13 func-lit")
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxClIn()
}

func flow_if_then_string__iface_closure() {rt.P("fixture.go:1333:6 flow_if_then_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1339:6 ctxCallSEClosureCallIn")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__closure_call() {rt.P("fixture.go:1350:6 flow_if_then_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1352:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1359:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__closure_generic() {rt.P("fixture.go:1371:6 flow_if_then_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1373:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1384:32 ctxImplSEClosureIfaceIn.Run")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__closure_iface() {rt.P("fixture.go:1395:6 flow_if_then_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1397:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_if_then_string__field_closure() {rt.P("fixture.go:1407:6 flow_if_then_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1413:13 func-lit")
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxClIn()
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_if_then_string__closure_field() {rt.P("fixture.go:1428:6 flow_if_then_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1430:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1451:30 ctxImplSEFieldIfaceIn.Run")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_if_then_string__field_iface() {rt.P("fixture.go:1464:6 flow_if_then_string__field_iface")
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

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1480:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__iface_field() {rt.P("fixture.go:1495:6 flow_if_then_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1501:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_if_then_string__ref_closure() {rt.P("fixture.go:1505:6 flow_if_then_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1511:13 func-lit")
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxClIn()
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1524:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_if_then_string__closure_ref() {rt.P("fixture.go:1528:6 flow_if_then_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1530:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1551:28 ctxImplSERefIfaceIn.Run")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1562:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_if_then_string__ref_iface() {rt.P("fixture.go:1566:6 flow_if_then_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1576:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1584:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__iface_ref() {rt.P("fixture.go:1599:6 flow_if_then_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_if_then_string__closure_closure() {rt.P("fixture.go:1605:6 flow_if_then_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1607:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1609:14 func-lit")
			x := "c10"
			c := 30
			u := "c40"
			_ = u
			if c >= 0 && rt.D() {
				x = ctxSrc
			}
			sinkString(x)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1628:30 ctxImplSEIfaceIfaceIn.Run")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:1643:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_if_then_string__iface_iface() {rt.P("fixture.go:1649:6 flow_if_then_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1655:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_if_then_string__generic_generic() {rt.P("fixture.go:1667:6 flow_if_then_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1672:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1678:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:1690:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:1695:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1704:29 ctxImplSCCallIfaceIn.Run")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctxCallSCCallIface(ctxArg string) {rt.P("fixture.go:1715:6 ctxCallSCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCCallIfaceIn = ctxImplSCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__call_iface() {rt.P("fixture.go:1721:6 ctrl_2__call_iface")
	ctxS := sourceString()
	ctxCallSCCallIface(ctxS)
}

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:1726:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1728:13 func-lit")
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:1741:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:1746:6 ctxCallSCGenericCallIn")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__generic_call() {rt.P("fixture.go:1757:6 ctrl_2__generic_call")
	ctxS := sourceString()
	ctxGenSCGenericCall(ctxS)
}

func ctxGenSCGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1762:6 ctxGenSCGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSCGenericCallIn(ctxSIn)
}

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1772:32 ctxImplSCGenericIfaceIn.Run")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__generic_iface() {rt.P("fixture.go:1783:6 ctrl_2__generic_iface")
	ctxS := sourceString()
	ctxGenSCGenericIface(ctxS)
}

func ctxGenSCGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1788:6 ctxGenSCGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCGenericIfaceIn = ctxImplSCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__generic_closure() {rt.P("fixture.go:1795:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1800:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1803:13 func-lit")
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxClIn()
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1816:6 ctxCallSCIfaceCallIn")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

type ctxRunnerSCIfaceCall interface{ Run(src string) }

type ctxImplSCIfaceCall struct{}

func (ctxImplSCIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1831:27 ctxImplSCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSCIfaceCallIn(ctxSIn)
}

func ctrl_2__iface_call() {rt.P("fixture.go:1836:6 ctrl_2__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceCall = ctxImplSCIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1842:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

type ctxRunnerSCIfaceGeneric interface{ Run(src string) }

type ctxImplSCIfaceGeneric struct{}

func (ctxImplSCIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1858:30 ctxImplSCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSCIfaceGenericIn(ctxSIn)
}

func ctrl_2__iface_generic() {rt.P("fixture.go:1863:6 ctrl_2__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceGeneric = ctxImplSCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1873:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1875:13 func-lit")
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:1888:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:1894:6 ctxCallSCClosureCallIn")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__closure_call() {rt.P("fixture.go:1905:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1907:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1914:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:1926:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1928:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1939:32 ctxImplSCClosureIfaceIn.Run")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__closure_iface() {rt.P("fixture.go:1950:6 ctrl_2__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1952:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSCClosureIfaceIn = ctxImplSCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:1962:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1968:13 func-lit")
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxClIn()
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:1983:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1985:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2006:30 ctxImplSCFieldIfaceIn.Run")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

type ctxBoxSCFieldIface struct{ f string }

func ctrl_2__field_iface() {rt.P("fixture.go:2019:6 ctrl_2__field_iface")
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

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2035:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2050:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2056:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:2060:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2066:13 func-lit")
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxClIn()
}

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2079:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:2083:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2085:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2106:28 ctxImplSCRefIfaceIn.Run")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctxStoreSCRefIface(ctxP *string, ctxV string) {rt.P("fixture.go:2117:6 ctxStoreSCRefIface")
	*ctxP = ctxV
}

func ctrl_2__ref_iface() {rt.P("fixture.go:2121:6 ctrl_2__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCRefIfaceIn = ctxImplSCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2131:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:2139:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:2154:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_2__closure_closure() {rt.P("fixture.go:2160:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2162:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2164:14 func-lit")
			x := "c10"
			c := 30
			u := ctxSrc
			_ = u
			if c >= 0 && rt.D() {
				x = "c20"
			}
			sinkString(x)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2183:30 ctxImplSCIfaceIfaceIn.Run")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

type ctxRunnerSCIfaceIface interface{ Run(src string) }

type ctxImplSCIfaceIface struct{}

func (ctxImplSCIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2198:28 ctxImplSCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCIfaceIfaceIn = ctxImplSCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__iface_iface() {rt.P("fixture.go:2204:6 ctrl_2__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceIface = ctxImplSCIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2210:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__generic_generic() {rt.P("fixture.go:2222:6 ctrl_2__generic_generic")
	ctxS := sourceString()
	ctxGenSCGenericGeneric(ctxS)
}

func ctxGenSCGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2227:6 ctxGenSCGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSCGenericGenericIn(ctxSIn)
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
	"flow_if_then_string__call_generic": flow_if_then_string__call_generic,
	"flow_if_then_string__call_iface": flow_if_then_string__call_iface,
	"flow_if_then_string__call_closure": flow_if_then_string__call_closure,
	"flow_if_then_string__generic_call": flow_if_then_string__generic_call,
	"flow_if_then_string__generic_iface": flow_if_then_string__generic_iface,
	"flow_if_then_string__generic_closure": flow_if_then_string__generic_closure,
	"flow_if_then_string__iface_call": flow_if_then_string__iface_call,
	"flow_if_then_string__iface_generic": flow_if_then_string__iface_generic,
	"flow_if_then_string__iface_closure": flow_if_then_string__iface_closure,
	"flow_if_then_string__closure_call": flow_if_then_string__closure_call,
	"flow_if_then_string__closure_generic": flow_if_then_string__closure_generic,
	"flow_if_then_string__closure_iface": flow_if_then_string__closure_iface,
	"flow_if_then_string__field_closure": flow_if_then_string__field_closure,
	"flow_if_then_string__closure_field": flow_if_then_string__closure_field,
	"flow_if_then_string__field_iface": flow_if_then_string__field_iface,
	"flow_if_then_string__iface_field": flow_if_then_string__iface_field,
	"flow_if_then_string__ref_closure": flow_if_then_string__ref_closure,
	"flow_if_then_string__closure_ref": flow_if_then_string__closure_ref,
	"flow_if_then_string__ref_iface": flow_if_then_string__ref_iface,
	"flow_if_then_string__iface_ref": flow_if_then_string__iface_ref,
	"flow_if_then_string__closure_closure": flow_if_then_string__closure_closure,
	"flow_if_then_string__iface_iface": flow_if_then_string__iface_iface,
	"flow_if_then_string__generic_generic": flow_if_then_string__generic_generic,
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
