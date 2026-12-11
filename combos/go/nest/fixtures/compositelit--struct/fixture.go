package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__call_generic struct{ x, y int }

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:15:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__call_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:27:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_struct_first__call_generic() {rt.P("fixture.go:32:6 flow_struct_first__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type flowPt_flow_struct_first__call_iface struct{ x, y int }

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:43:28 ctxImplECallIfaceIn.Run")
	s := flowPt_flow_struct_first__call_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:54:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_struct_first__call_iface() {rt.P("fixture.go:60:6 flow_struct_first__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

type flowPt_flow_struct_first__call_closure struct{ x, y int }

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:67:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:69:13 func-lit")
		s := flowPt_flow_struct_first__call_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

func flow_struct_first__call_closure() {rt.P("fixture.go:82:6 flow_struct_first__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

type flowPt_flow_struct_first__generic_call struct{ x, y int }

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:89:6 ctxCallEGenericCallIn")
	s := flowPt_flow_struct_first__generic_call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__generic_call() {rt.P("fixture.go:100:6 flow_struct_first__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:105:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type flowPt_flow_struct_first__generic_iface struct{ x, y int }

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:117:31 ctxImplEGenericIfaceIn.Run")
	s := flowPt_flow_struct_first__generic_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__generic_iface() {rt.P("fixture.go:128:6 flow_struct_first__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:133:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_flow_struct_first__generic_closure struct{ x, y int }

func flow_struct_first__generic_closure() {rt.P("fixture.go:142:6 flow_struct_first__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:147:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:150:13 func-lit")
		s := flowPt_flow_struct_first__generic_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

type flowPt_flow_struct_first__iface_call struct{ x, y int }

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:165:6 ctxCallEIfaceCallIn")
	s := flowPt_flow_struct_first__iface_call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:180:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_struct_first__iface_call() {rt.P("fixture.go:185:6 flow_struct_first__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__iface_generic struct{ x, y int }

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:193:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__iface_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:209:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_struct_first__iface_generic() {rt.P("fixture.go:214:6 flow_struct_first__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__iface_closure struct{ x, y int }

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:226:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:228:13 func-lit")
		s := flowPt_flow_struct_first__iface_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

func flow_struct_first__iface_closure() {rt.P("fixture.go:241:6 flow_struct_first__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__closure_call struct{ x, y int }

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:249:6 ctxCallEClosureCallIn")
	s := flowPt_flow_struct_first__closure_call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__closure_call() {rt.P("fixture.go:260:6 flow_struct_first__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:262:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_flow_struct_first__closure_generic struct{ x, y int }

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:271:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__closure_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__closure_generic() {rt.P("fixture.go:283:6 flow_struct_first__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:285:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_flow_struct_first__closure_iface struct{ x, y int }

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:298:31 ctxImplEClosureIfaceIn.Run")
	s := flowPt_flow_struct_first__closure_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__closure_iface() {rt.P("fixture.go:309:6 flow_struct_first__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:311:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowPt_flow_struct_first__field_closure struct{ x, y int }

type ctxBoxEFieldClosure struct{ f int }

func flow_struct_first__field_closure() {rt.P("fixture.go:323:6 flow_struct_first__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:329:13 func-lit")
		s := flowPt_flow_struct_first__field_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

type flowPt_flow_struct_first__closure_field struct{ x, y int }

type ctxBoxEClosureFieldIn struct{ f int }

func flow_struct_first__closure_field() {rt.P("fixture.go:346:6 flow_struct_first__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:348:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := flowPt_flow_struct_first__closure_field{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxCl()
}

type flowPt_flow_struct_first__field_iface struct{ x, y int }

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:371:29 ctxImplEFieldIfaceIn.Run")
	s := flowPt_flow_struct_first__field_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxBoxEFieldIface struct{ f int }

func flow_struct_first__field_iface() {rt.P("fixture.go:384:6 flow_struct_first__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_flow_struct_first__iface_field struct{ x, y int }

type ctxBoxEIfaceFieldIn struct{ f int }

type ctxRunnerEIfaceField interface{ Run(src int) }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:402:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := flowPt_flow_struct_first__iface_field{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__iface_field() {rt.P("fixture.go:417:6 flow_struct_first__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__ref_closure struct{ x, y int }

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:425:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_struct_first__ref_closure() {rt.P("fixture.go:429:6 flow_struct_first__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:435:13 func-lit")
		s := flowPt_flow_struct_first__ref_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

type flowPt_flow_struct_first__closure_ref struct{ x, y int }

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:450:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_struct_first__closure_ref() {rt.P("fixture.go:454:6 flow_struct_first__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:456:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := flowPt_flow_struct_first__closure_ref{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxCl()
}

type flowPt_flow_struct_first__ref_iface struct{ x, y int }

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:479:27 ctxImplERefIfaceIn.Run")
	s := flowPt_flow_struct_first__ref_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:490:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_struct_first__ref_iface() {rt.P("fixture.go:494:6 flow_struct_first__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_flow_struct_first__iface_ref struct{ x, y int }

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:506:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:514:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := flowPt_flow_struct_first__iface_ref{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__iface_ref() {rt.P("fixture.go:529:6 flow_struct_first__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__closure_closure struct{ x, y int }

func flow_struct_first__closure_closure() {rt.P("fixture.go:537:6 flow_struct_first__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:539:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:541:14 func-lit")
			s := flowPt_flow_struct_first__closure_closure{x: ctxSrc, y: 20}
			u := 30
			_ = u
			r := s.x
			if rt.D() {
				r = s.y
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowPt_flow_struct_first__iface_iface struct{ x, y int }

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:562:29 ctxImplEIfaceIfaceIn.Run")
	s := flowPt_flow_struct_first__iface_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:577:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_struct_first__iface_iface() {rt.P("fixture.go:583:6 flow_struct_first__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__generic_generic struct{ x, y int }

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:591:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__generic_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__generic_generic() {rt.P("fixture.go:603:6 flow_struct_first__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:608:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

type flowPt_ctrl_1__call_generic struct{ x, y int }

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:616:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__call_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:628:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:633:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

type flowPt_ctrl_1__call_iface struct{ x, y int }

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:644:28 ctxImplCCallIfaceIn.Run")
	s := flowPt_ctrl_1__call_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctxCallCCallIface(ctxArg int) {rt.P("fixture.go:655:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__call_iface() {rt.P("fixture.go:661:6 ctrl_1__call_iface")
	ctxS := source()
	ctxCallCCallIface(ctxS)
}

type flowPt_ctrl_1__call_closure struct{ x, y int }

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:668:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:670:13 func-lit")
		s := flowPt_ctrl_1__call_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:683:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

type flowPt_ctrl_1__generic_call struct{ x, y int }

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:690:6 ctxCallCGenericCallIn")
	s := flowPt_ctrl_1__generic_call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__generic_call() {rt.P("fixture.go:701:6 ctrl_1__generic_call")
	ctxS := source()
	ctxGenCGenericCall(ctxS)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:706:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallCGenericCallIn(ctxSIn)
}

type flowPt_ctrl_1__generic_iface struct{ x, y int }

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:718:31 ctxImplCGenericIfaceIn.Run")
	s := flowPt_ctrl_1__generic_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__generic_iface() {rt.P("fixture.go:729:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxGenCGenericIface(ctxS)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:734:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_ctrl_1__generic_closure struct{ x, y int }

func ctrl_1__generic_closure() {rt.P("fixture.go:743:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:748:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:751:13 func-lit")
		s := flowPt_ctrl_1__generic_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

type flowPt_ctrl_1__iface_call struct{ x, y int }

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:766:6 ctxCallCIfaceCallIn")
	s := flowPt_ctrl_1__iface_call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxRunnerCIfaceCall interface{ Run(src int) }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) {rt.P("fixture.go:781:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallCIfaceCallIn(ctxSIn)
}

func ctrl_1__iface_call() {rt.P("fixture.go:786:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__iface_generic struct{ x, y int }

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:794:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__iface_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:810:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenCIfaceGenericIn(ctxSIn)
}

func ctrl_1__iface_generic() {rt.P("fixture.go:815:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__iface_closure struct{ x, y int }

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:827:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:829:13 func-lit")
		s := flowPt_ctrl_1__iface_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:842:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__closure_call struct{ x, y int }

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:850:6 ctxCallCClosureCallIn")
	s := flowPt_ctrl_1__closure_call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__closure_call() {rt.P("fixture.go:861:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:863:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_ctrl_1__closure_generic struct{ x, y int }

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:872:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__closure_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:884:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:886:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_ctrl_1__closure_iface struct{ x, y int }

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:899:31 ctxImplCClosureIfaceIn.Run")
	s := flowPt_ctrl_1__closure_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__closure_iface() {rt.P("fixture.go:910:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:912:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowPt_ctrl_1__field_closure struct{ x, y int }

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:924:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:930:13 func-lit")
		s := flowPt_ctrl_1__field_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

type flowPt_ctrl_1__closure_field struct{ x, y int }

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:947:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:949:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := flowPt_ctrl_1__closure_field{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxCl()
}

type flowPt_ctrl_1__field_iface struct{ x, y int }

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:972:29 ctxImplCFieldIfaceIn.Run")
	s := flowPt_ctrl_1__field_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxBoxCFieldIface struct{ f int }

func ctrl_1__field_iface() {rt.P("fixture.go:985:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_ctrl_1__iface_field struct{ x, y int }

type ctxBoxCIfaceFieldIn struct{ f int }

type ctxRunnerCIfaceField interface{ Run(src int) }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:1003:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := flowPt_ctrl_1__iface_field{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__iface_field() {rt.P("fixture.go:1018:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__ref_closure struct{ x, y int }

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:1026:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1030:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1036:13 func-lit")
		s := flowPt_ctrl_1__ref_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxClIn()
}

type flowPt_ctrl_1__closure_ref struct{ x, y int }

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1051:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1055:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1057:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := flowPt_ctrl_1__closure_ref{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxCl()
}

type flowPt_ctrl_1__ref_iface struct{ x, y int }

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1080:27 ctxImplCRefIfaceIn.Run")
	s := flowPt_ctrl_1__ref_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctxStoreCRefIface(ctxP *int, ctxV int) {rt.P("fixture.go:1091:6 ctxStoreCRefIface")
	*ctxP = ctxV
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1095:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_ctrl_1__iface_ref struct{ x, y int }

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1107:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:1115:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := flowPt_ctrl_1__iface_ref{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1130:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__closure_closure struct{ x, y int }

func ctrl_1__closure_closure() {rt.P("fixture.go:1138:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1140:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1142:14 func-lit")
			s := flowPt_ctrl_1__closure_closure{x: 10, y: 20}
			u := ctxSrc
			_ = u
			r := s.x
			if rt.D() {
				r = s.y
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowPt_ctrl_1__iface_iface struct{ x, y int }

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1163:29 ctxImplCIfaceIfaceIn.Run")
	s := flowPt_ctrl_1__iface_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type ctxRunnerCIfaceIface interface{ Run(src int) }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) {rt.P("fixture.go:1178:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1184:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__generic_generic struct{ x, y int }

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1192:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__generic_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1204:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxGenCGenericGeneric(ctxS)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:1209:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenCGenericGenericIn(ctxSIn)
}

type flowPt_flow_struct_first_string__call_generic struct{ x, y string }

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1217:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_flow_struct_first_string__call_generic{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1229:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_struct_first_string__call_generic() {rt.P("fixture.go:1234:6 flow_struct_first_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type flowPt_flow_struct_first_string__call_iface struct{ x, y string }

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1245:29 ctxImplSECallIfaceIn.Run")
	s := flowPt_flow_struct_first_string__call_iface{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1256:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_struct_first_string__call_iface() {rt.P("fixture.go:1262:6 flow_struct_first_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

type flowPt_flow_struct_first_string__call_closure struct{ x, y string }

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1269:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1271:13 func-lit")
		s := flowPt_flow_struct_first_string__call_closure{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_struct_first_string__call_closure() {rt.P("fixture.go:1284:6 flow_struct_first_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

type flowPt_flow_struct_first_string__generic_call struct{ x, y string }

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1291:6 ctxCallSEGenericCallIn")
	s := flowPt_flow_struct_first_string__generic_call{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__generic_call() {rt.P("fixture.go:1302:6 flow_struct_first_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1307:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type flowPt_flow_struct_first_string__generic_iface struct{ x, y string }

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1319:32 ctxImplSEGenericIfaceIn.Run")
	s := flowPt_flow_struct_first_string__generic_iface{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__generic_iface() {rt.P("fixture.go:1330:6 flow_struct_first_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1335:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_flow_struct_first_string__generic_closure struct{ x, y string }

func flow_struct_first_string__generic_closure() {rt.P("fixture.go:1344:6 flow_struct_first_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1349:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1352:13 func-lit")
		s := flowPt_flow_struct_first_string__generic_closure{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowPt_flow_struct_first_string__iface_call struct{ x, y string }

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1367:6 ctxCallSEIfaceCallIn")
	s := flowPt_flow_struct_first_string__iface_call{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1382:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_struct_first_string__iface_call() {rt.P("fixture.go:1387:6 flow_struct_first_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first_string__iface_generic struct{ x, y string }

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1395:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_flow_struct_first_string__iface_generic{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1411:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_struct_first_string__iface_generic() {rt.P("fixture.go:1416:6 flow_struct_first_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first_string__iface_closure struct{ x, y string }

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1428:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1430:13 func-lit")
		s := flowPt_flow_struct_first_string__iface_closure{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_struct_first_string__iface_closure() {rt.P("fixture.go:1443:6 flow_struct_first_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first_string__closure_call struct{ x, y string }

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1451:6 ctxCallSEClosureCallIn")
	s := flowPt_flow_struct_first_string__closure_call{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__closure_call() {rt.P("fixture.go:1462:6 flow_struct_first_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1464:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_flow_struct_first_string__closure_generic struct{ x, y string }

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1473:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_flow_struct_first_string__closure_generic{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__closure_generic() {rt.P("fixture.go:1485:6 flow_struct_first_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1487:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_flow_struct_first_string__closure_iface struct{ x, y string }

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1500:32 ctxImplSEClosureIfaceIn.Run")
	s := flowPt_flow_struct_first_string__closure_iface{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__closure_iface() {rt.P("fixture.go:1511:6 flow_struct_first_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1513:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowPt_flow_struct_first_string__field_closure struct{ x, y string }

type ctxBoxSEFieldClosure struct{ f string }

func flow_struct_first_string__field_closure() {rt.P("fixture.go:1525:6 flow_struct_first_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1531:13 func-lit")
		s := flowPt_flow_struct_first_string__field_closure{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowPt_flow_struct_first_string__closure_field struct{ x, y string }

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_struct_first_string__closure_field() {rt.P("fixture.go:1548:6 flow_struct_first_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1550:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := flowPt_flow_struct_first_string__closure_field{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxCl()
}

type flowPt_flow_struct_first_string__field_iface struct{ x, y string }

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1573:30 ctxImplSEFieldIfaceIn.Run")
	s := flowPt_flow_struct_first_string__field_iface{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_struct_first_string__field_iface() {rt.P("fixture.go:1586:6 flow_struct_first_string__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEFieldIfaceIn = ctxImplSEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_flow_struct_first_string__iface_field struct{ x, y string }

type ctxBoxSEIfaceFieldIn struct{ f string }

type ctxRunnerSEIfaceField interface{ Run(src string) }

type ctxImplSEIfaceField struct{}

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1604:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := flowPt_flow_struct_first_string__iface_field{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__iface_field() {rt.P("fixture.go:1619:6 flow_struct_first_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first_string__ref_closure struct{ x, y string }

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1627:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_struct_first_string__ref_closure() {rt.P("fixture.go:1631:6 flow_struct_first_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1637:13 func-lit")
		s := flowPt_flow_struct_first_string__ref_closure{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowPt_flow_struct_first_string__closure_ref struct{ x, y string }

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1652:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_struct_first_string__closure_ref() {rt.P("fixture.go:1656:6 flow_struct_first_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1658:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := flowPt_flow_struct_first_string__closure_ref{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxCl()
}

type flowPt_flow_struct_first_string__ref_iface struct{ x, y string }

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1681:28 ctxImplSERefIfaceIn.Run")
	s := flowPt_flow_struct_first_string__ref_iface{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1692:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_struct_first_string__ref_iface() {rt.P("fixture.go:1696:6 flow_struct_first_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_flow_struct_first_string__iface_ref struct{ x, y string }

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1708:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1716:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := flowPt_flow_struct_first_string__iface_ref{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__iface_ref() {rt.P("fixture.go:1731:6 flow_struct_first_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first_string__closure_closure struct{ x, y string }

func flow_struct_first_string__closure_closure() {rt.P("fixture.go:1739:6 flow_struct_first_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1741:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1743:14 func-lit")
			s := flowPt_flow_struct_first_string__closure_closure{x: ctxSrc, y: "c20"}
			u := "c30"
			_ = u
			r := s.x
			if rt.D() {
				r = s.y
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowPt_flow_struct_first_string__iface_iface struct{ x, y string }

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1764:30 ctxImplSEIfaceIfaceIn.Run")
	s := flowPt_flow_struct_first_string__iface_iface{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:1779:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_struct_first_string__iface_iface() {rt.P("fixture.go:1785:6 flow_struct_first_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first_string__generic_generic struct{ x, y string }

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1793:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_flow_struct_first_string__generic_generic{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__generic_generic() {rt.P("fixture.go:1805:6 flow_struct_first_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1810:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

type flowPt_ctrl_2__call_generic struct{ x, y string }

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1818:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_ctrl_2__call_generic{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:1830:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:1835:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

type flowPt_ctrl_2__call_iface struct{ x, y string }

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1846:29 ctxImplSCCallIfaceIn.Run")
	s := flowPt_ctrl_2__call_iface{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctxCallSCCallIface(ctxArg string) {rt.P("fixture.go:1857:6 ctxCallSCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCCallIfaceIn = ctxImplSCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__call_iface() {rt.P("fixture.go:1863:6 ctrl_2__call_iface")
	ctxS := sourceString()
	ctxCallSCCallIface(ctxS)
}

type flowPt_ctrl_2__call_closure struct{ x, y string }

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:1870:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1872:13 func-lit")
		s := flowPt_ctrl_2__call_closure{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:1885:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

type flowPt_ctrl_2__generic_call struct{ x, y string }

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:1892:6 ctxCallSCGenericCallIn")
	s := flowPt_ctrl_2__generic_call{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__generic_call() {rt.P("fixture.go:1903:6 ctrl_2__generic_call")
	ctxS := sourceString()
	ctxGenSCGenericCall(ctxS)
}

func ctxGenSCGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1908:6 ctxGenSCGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSCGenericCallIn(ctxSIn)
}

type flowPt_ctrl_2__generic_iface struct{ x, y string }

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1920:32 ctxImplSCGenericIfaceIn.Run")
	s := flowPt_ctrl_2__generic_iface{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__generic_iface() {rt.P("fixture.go:1931:6 ctrl_2__generic_iface")
	ctxS := sourceString()
	ctxGenSCGenericIface(ctxS)
}

func ctxGenSCGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1936:6 ctxGenSCGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCGenericIfaceIn = ctxImplSCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_ctrl_2__generic_closure struct{ x, y string }

func ctrl_2__generic_closure() {rt.P("fixture.go:1945:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1950:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1953:13 func-lit")
		s := flowPt_ctrl_2__generic_closure{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowPt_ctrl_2__iface_call struct{ x, y string }

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1968:6 ctxCallSCIfaceCallIn")
	s := flowPt_ctrl_2__iface_call{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxRunnerSCIfaceCall interface{ Run(src string) }

type ctxImplSCIfaceCall struct{}

func (ctxImplSCIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1983:27 ctxImplSCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSCIfaceCallIn(ctxSIn)
}

func ctrl_2__iface_call() {rt.P("fixture.go:1988:6 ctrl_2__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceCall = ctxImplSCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__iface_generic struct{ x, y string }

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1996:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_ctrl_2__iface_generic{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxRunnerSCIfaceGeneric interface{ Run(src string) }

type ctxImplSCIfaceGeneric struct{}

func (ctxImplSCIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:2012:30 ctxImplSCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSCIfaceGenericIn(ctxSIn)
}

func ctrl_2__iface_generic() {rt.P("fixture.go:2017:6 ctrl_2__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceGeneric = ctxImplSCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__iface_closure struct{ x, y string }

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:2029:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2031:13 func-lit")
		s := flowPt_ctrl_2__iface_closure{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:2044:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__closure_call struct{ x, y string }

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:2052:6 ctxCallSCClosureCallIn")
	s := flowPt_ctrl_2__closure_call{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__closure_call() {rt.P("fixture.go:2063:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2065:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_ctrl_2__closure_generic struct{ x, y string }

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2074:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_ctrl_2__closure_generic{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:2086:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2088:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowPt_ctrl_2__closure_iface struct{ x, y string }

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2101:32 ctxImplSCClosureIfaceIn.Run")
	s := flowPt_ctrl_2__closure_iface{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__closure_iface() {rt.P("fixture.go:2112:6 ctrl_2__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2114:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSCClosureIfaceIn = ctxImplSCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowPt_ctrl_2__field_closure struct{ x, y string }

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:2126:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2132:13 func-lit")
		s := flowPt_ctrl_2__field_closure{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowPt_ctrl_2__closure_field struct{ x, y string }

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:2149:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2151:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := flowPt_ctrl_2__closure_field{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxCl()
}

type flowPt_ctrl_2__field_iface struct{ x, y string }

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2174:30 ctxImplSCFieldIfaceIn.Run")
	s := flowPt_ctrl_2__field_iface{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxBoxSCFieldIface struct{ f string }

func ctrl_2__field_iface() {rt.P("fixture.go:2187:6 ctrl_2__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCFieldIfaceIn = ctxImplSCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_ctrl_2__iface_field struct{ x, y string }

type ctxBoxSCIfaceFieldIn struct{ f string }

type ctxRunnerSCIfaceField interface{ Run(src string) }

type ctxImplSCIfaceField struct{}

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2205:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := flowPt_ctrl_2__iface_field{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2220:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__ref_closure struct{ x, y string }

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2228:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:2232:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2238:13 func-lit")
		s := flowPt_ctrl_2__ref_closure{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowPt_ctrl_2__closure_ref struct{ x, y string }

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2253:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:2257:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2259:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := flowPt_ctrl_2__closure_ref{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxCl()
}

type flowPt_ctrl_2__ref_iface struct{ x, y string }

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2282:28 ctxImplSCRefIfaceIn.Run")
	s := flowPt_ctrl_2__ref_iface{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctxStoreSCRefIface(ctxP *string, ctxV string) {rt.P("fixture.go:2293:6 ctxStoreSCRefIface")
	*ctxP = ctxV
}

func ctrl_2__ref_iface() {rt.P("fixture.go:2297:6 ctrl_2__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCRefIfaceIn = ctxImplSCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowPt_ctrl_2__iface_ref struct{ x, y string }

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2309:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:2317:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := flowPt_ctrl_2__iface_ref{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:2332:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__closure_closure struct{ x, y string }

func ctrl_2__closure_closure() {rt.P("fixture.go:2340:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2342:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2344:14 func-lit")
			s := flowPt_ctrl_2__closure_closure{x: "c10", y: "c20"}
			u := ctxSrc
			_ = u
			r := s.x
			if rt.D() {
				r = s.y
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowPt_ctrl_2__iface_iface struct{ x, y string }

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2365:30 ctxImplSCIfaceIfaceIn.Run")
	s := flowPt_ctrl_2__iface_iface{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type ctxRunnerSCIfaceIface interface{ Run(src string) }

type ctxImplSCIfaceIface struct{}

func (ctxImplSCIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2380:28 ctxImplSCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCIfaceIfaceIn = ctxImplSCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__iface_iface() {rt.P("fixture.go:2386:6 ctrl_2__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceIface = ctxImplSCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__generic_generic struct{ x, y string }

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2394:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	s := flowPt_ctrl_2__generic_generic{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__generic_generic() {rt.P("fixture.go:2406:6 ctrl_2__generic_generic")
	ctxS := sourceString()
	ctxGenSCGenericGeneric(ctxS)
}

func ctxGenSCGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2411:6 ctxGenSCGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSCGenericGenericIn(ctxSIn)
}

var flowVariants = map[string]func(){
	"flow_struct_first__call_generic": flow_struct_first__call_generic,
	"flow_struct_first__call_iface": flow_struct_first__call_iface,
	"flow_struct_first__call_closure": flow_struct_first__call_closure,
	"flow_struct_first__generic_call": flow_struct_first__generic_call,
	"flow_struct_first__generic_iface": flow_struct_first__generic_iface,
	"flow_struct_first__generic_closure": flow_struct_first__generic_closure,
	"flow_struct_first__iface_call": flow_struct_first__iface_call,
	"flow_struct_first__iface_generic": flow_struct_first__iface_generic,
	"flow_struct_first__iface_closure": flow_struct_first__iface_closure,
	"flow_struct_first__closure_call": flow_struct_first__closure_call,
	"flow_struct_first__closure_generic": flow_struct_first__closure_generic,
	"flow_struct_first__closure_iface": flow_struct_first__closure_iface,
	"flow_struct_first__field_closure": flow_struct_first__field_closure,
	"flow_struct_first__closure_field": flow_struct_first__closure_field,
	"flow_struct_first__field_iface": flow_struct_first__field_iface,
	"flow_struct_first__iface_field": flow_struct_first__iface_field,
	"flow_struct_first__ref_closure": flow_struct_first__ref_closure,
	"flow_struct_first__closure_ref": flow_struct_first__closure_ref,
	"flow_struct_first__ref_iface": flow_struct_first__ref_iface,
	"flow_struct_first__iface_ref": flow_struct_first__iface_ref,
	"flow_struct_first__closure_closure": flow_struct_first__closure_closure,
	"flow_struct_first__iface_iface": flow_struct_first__iface_iface,
	"flow_struct_first__generic_generic": flow_struct_first__generic_generic,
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
	"flow_struct_first_string__call_generic": flow_struct_first_string__call_generic,
	"flow_struct_first_string__call_iface": flow_struct_first_string__call_iface,
	"flow_struct_first_string__call_closure": flow_struct_first_string__call_closure,
	"flow_struct_first_string__generic_call": flow_struct_first_string__generic_call,
	"flow_struct_first_string__generic_iface": flow_struct_first_string__generic_iface,
	"flow_struct_first_string__generic_closure": flow_struct_first_string__generic_closure,
	"flow_struct_first_string__iface_call": flow_struct_first_string__iface_call,
	"flow_struct_first_string__iface_generic": flow_struct_first_string__iface_generic,
	"flow_struct_first_string__iface_closure": flow_struct_first_string__iface_closure,
	"flow_struct_first_string__closure_call": flow_struct_first_string__closure_call,
	"flow_struct_first_string__closure_generic": flow_struct_first_string__closure_generic,
	"flow_struct_first_string__closure_iface": flow_struct_first_string__closure_iface,
	"flow_struct_first_string__field_closure": flow_struct_first_string__field_closure,
	"flow_struct_first_string__closure_field": flow_struct_first_string__closure_field,
	"flow_struct_first_string__field_iface": flow_struct_first_string__field_iface,
	"flow_struct_first_string__iface_field": flow_struct_first_string__iface_field,
	"flow_struct_first_string__ref_closure": flow_struct_first_string__ref_closure,
	"flow_struct_first_string__closure_ref": flow_struct_first_string__closure_ref,
	"flow_struct_first_string__ref_iface": flow_struct_first_string__ref_iface,
	"flow_struct_first_string__iface_ref": flow_struct_first_string__iface_ref,
	"flow_struct_first_string__closure_closure": flow_struct_first_string__closure_closure,
	"flow_struct_first_string__iface_iface": flow_struct_first_string__iface_iface,
	"flow_struct_first_string__generic_generic": flow_struct_first_string__generic_generic,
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
