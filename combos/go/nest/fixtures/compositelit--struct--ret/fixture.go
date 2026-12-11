package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__call_generic struct{ x, y int }

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:15:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__call_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctxCallECallGeneric(ctxArg int) int {rt.P("fixture.go:27:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenECallGenericIn(ctxSIn)
	return ctxRIn
}

func flow_struct_first__call_generic() {rt.P("fixture.go:33:6 flow_struct_first__call_generic")
	ctxS := source()
	ctxR := ctxCallECallGeneric(ctxS)
	sink(ctxR)
}

type flowPt_flow_struct_first__call_iface struct{ x, y int }

type ctxRunnerECallIfaceIn interface{ Run(src int) int }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:45:28 ctxImplECallIfaceIn.Run")
	s := flowPt_flow_struct_first__call_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctxCallECallIface(ctxArg int) int {rt.P("fixture.go:56:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_struct_first__call_iface() {rt.P("fixture.go:63:6 flow_struct_first__call_iface")
	ctxS := source()
	ctxR := ctxCallECallIface(ctxS)
	sink(ctxR)
}

type flowPt_flow_struct_first__call_closure struct{ x, y int }

func ctxCallECallClosure(ctxArg int) int {rt.P("fixture.go:71:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:73:13 func-lit")
		s := flowPt_flow_struct_first__call_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_struct_first__call_closure() {rt.P("fixture.go:87:6 flow_struct_first__call_closure")
	ctxS := source()
	ctxR := ctxCallECallClosure(ctxS)
	sink(ctxR)
}

type flowPt_flow_struct_first__generic_call struct{ x, y int }

func ctxCallEGenericCallIn(ctxSrc int) int {rt.P("fixture.go:95:6 ctxCallEGenericCallIn")
	s := flowPt_flow_struct_first__generic_call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__generic_call() {rt.P("fixture.go:106:6 flow_struct_first__generic_call")
	ctxS := source()
	ctxR := ctxGenEGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:112:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallEGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowPt_flow_struct_first__generic_iface struct{ x, y int }

type ctxRunnerEGenericIfaceIn interface{ Run(src int) int }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:125:31 ctxImplEGenericIfaceIn.Run")
	s := flowPt_flow_struct_first__generic_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__generic_iface() {rt.P("fixture.go:136:6 flow_struct_first__generic_iface")
	ctxS := source()
	ctxR := ctxGenEGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:142:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowPt_flow_struct_first__generic_closure struct{ x, y int }

func flow_struct_first__generic_closure() {rt.P("fixture.go:152:6 flow_struct_first__generic_closure")
	ctxS := source()
	ctxR := ctxGenEGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:158:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:161:13 func-lit")
		s := flowPt_flow_struct_first__generic_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowPt_flow_struct_first__iface_call struct{ x, y int }

func ctxCallEIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:177:6 ctxCallEIfaceCallIn")
	s := flowPt_flow_struct_first__iface_call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxRunnerEIfaceCall interface{ Run(src int) int }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:192:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallEIfaceCallIn(ctxSIn)
	return ctxRIn
}

func flow_struct_first__iface_call() {rt.P("fixture.go:198:6 flow_struct_first__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_struct_first__iface_generic struct{ x, y int }

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:207:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__iface_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) int }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:223:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenEIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func flow_struct_first__iface_generic() {rt.P("fixture.go:229:6 flow_struct_first__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_struct_first__iface_closure struct{ x, y int }

type ctxRunnerEIfaceClosure interface{ Run(src int) int }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:242:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:244:13 func-lit")
		s := flowPt_flow_struct_first__iface_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_struct_first__iface_closure() {rt.P("fixture.go:258:6 flow_struct_first__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_struct_first__closure_call struct{ x, y int }

func ctxCallEClosureCallIn(ctxSrc int) int {rt.P("fixture.go:267:6 ctxCallEClosureCallIn")
	s := flowPt_flow_struct_first__closure_call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__closure_call() {rt.P("fixture.go:278:6 flow_struct_first__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:280:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallEClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_struct_first__closure_generic struct{ x, y int }

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:291:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__closure_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__closure_generic() {rt.P("fixture.go:303:6 flow_struct_first__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:305:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenEClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_struct_first__closure_iface struct{ x, y int }

type ctxRunnerEClosureIfaceIn interface{ Run(src int) int }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:320:31 ctxImplEClosureIfaceIn.Run")
	s := flowPt_flow_struct_first__closure_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__closure_iface() {rt.P("fixture.go:331:6 flow_struct_first__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:333:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_struct_first__field_closure struct{ x, y int }

type ctxBoxEFieldClosure struct{ f int }

func (ctxB *ctxBoxEFieldClosure) Run(ctxArg int) {rt.P("fixture.go:347:34 ctxBoxEFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:349:13 func-lit")
		s := flowPt_flow_struct_first__field_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func flow_struct_first__field_closure() {rt.P("fixture.go:363:6 flow_struct_first__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_struct_first__closure_field struct{ x, y int }

type ctxBoxEClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxEClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:375:38 ctxBoxEClosureFieldIn.Run")
	s := flowPt_flow_struct_first__closure_field{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxBIn.f = r
}

func flow_struct_first__closure_field() {rt.P("fixture.go:386:6 flow_struct_first__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:388:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_struct_first__field_iface struct{ x, y int }

type ctxRunnerEFieldIfaceIn interface{ Run(src int) int }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:405:29 ctxImplEFieldIfaceIn.Run")
	s := flowPt_flow_struct_first__field_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxBoxEFieldIface struct{ f int }

func (ctxB *ctxBoxEFieldIface) Run(ctxArg int) {rt.P("fixture.go:418:32 ctxBoxEFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func flow_struct_first__field_iface() {rt.P("fixture.go:425:6 flow_struct_first__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_struct_first__iface_field struct{ x, y int }

type ctxBoxEIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxEIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:437:36 ctxBoxEIfaceFieldIn.Run")
	s := flowPt_flow_struct_first__iface_field{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxBIn.f = r
}

type ctxRunnerEIfaceField interface{ Run(src int) int }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) int {rt.P("fixture.go:452:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func flow_struct_first__iface_field() {rt.P("fixture.go:460:6 flow_struct_first__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_struct_first__ref_closure struct{ x, y int }

func ctxOutERefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:469:6 ctxOutERefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:471:13 func-lit")
		s := flowPt_flow_struct_first__ref_closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func flow_struct_first__ref_closure() {rt.P("fixture.go:485:6 flow_struct_first__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutERefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_flow_struct_first__closure_ref struct{ x, y int }

func ctxOutEClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:495:6 ctxOutEClosureRefIn")
	s := flowPt_flow_struct_first__closure_ref{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	*ctxOIn = r
}

func flow_struct_first__closure_ref() {rt.P("fixture.go:506:6 flow_struct_first__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:508:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutEClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_struct_first__ref_iface struct{ x, y int }

type ctxRunnerERefIfaceIn interface{ Run(src int) int }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:525:27 ctxImplERefIfaceIn.Run")
	s := flowPt_flow_struct_first__ref_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctxOutERefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:536:6 ctxOutERefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func flow_struct_first__ref_iface() {rt.P("fixture.go:543:6 flow_struct_first__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutERefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_flow_struct_first__iface_ref struct{ x, y int }

func ctxOutEIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:553:6 ctxOutEIfaceRefIn")
	s := flowPt_flow_struct_first__iface_ref{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	*ctxOIn = r
}

type ctxRunnerEIfaceRef interface{ Run(src int) int }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:568:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutEIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func flow_struct_first__iface_ref() {rt.P("fixture.go:576:6 flow_struct_first__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_struct_first__closure_closure struct{ x, y int }

func flow_struct_first__closure_closure() {rt.P("fixture.go:585:6 flow_struct_first__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:587:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:589:14 func-lit")
			s := flowPt_flow_struct_first__closure_closure{x: ctxSrc, y: 20}
			u := 30
			_ = u
			r := s.x
			if rt.D() {
				r = s.y
			}
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_struct_first__iface_iface struct{ x, y int }

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) int }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:612:29 ctxImplEIfaceIfaceIn.Run")
	s := flowPt_flow_struct_first__iface_iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxRunnerEIfaceIface interface{ Run(src int) int }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:627:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_struct_first__iface_iface() {rt.P("fixture.go:634:6 flow_struct_first__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_struct_first__generic_generic struct{ x, y int }

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:643:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_flow_struct_first__generic_generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__generic_generic() {rt.P("fixture.go:655:6 flow_struct_first__generic_generic")
	ctxS := source()
	ctxR := ctxGenEGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:661:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenEGenericGenericIn(ctxSIn)
	return ctxRIn
}

type flowPt_ctrl_1__call_generic struct{ x, y int }

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:670:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__call_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctxCallCCallGeneric(ctxArg int) int {rt.P("fixture.go:682:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCCallGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__call_generic() {rt.P("fixture.go:688:6 ctrl_1__call_generic")
	ctxS := source()
	ctxR := ctxCallCCallGeneric(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__call_iface struct{ x, y int }

type ctxRunnerCCallIfaceIn interface{ Run(src int) int }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:700:28 ctxImplCCallIfaceIn.Run")
	s := flowPt_ctrl_1__call_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctxCallCCallIface(ctxArg int) int {rt.P("fixture.go:711:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__call_iface() {rt.P("fixture.go:718:6 ctrl_1__call_iface")
	ctxS := source()
	ctxR := ctxCallCCallIface(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__call_closure struct{ x, y int }

func ctxCallCCallClosure(ctxArg int) int {rt.P("fixture.go:726:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:728:13 func-lit")
		s := flowPt_ctrl_1__call_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__call_closure() {rt.P("fixture.go:742:6 ctrl_1__call_closure")
	ctxS := source()
	ctxR := ctxCallCCallClosure(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__generic_call struct{ x, y int }

func ctxCallCGenericCallIn(ctxSrc int) int {rt.P("fixture.go:750:6 ctxCallCGenericCallIn")
	s := flowPt_ctrl_1__generic_call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__generic_call() {rt.P("fixture.go:761:6 ctrl_1__generic_call")
	ctxS := source()
	ctxR := ctxGenCGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:767:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallCGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowPt_ctrl_1__generic_iface struct{ x, y int }

type ctxRunnerCGenericIfaceIn interface{ Run(src int) int }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:780:31 ctxImplCGenericIfaceIn.Run")
	s := flowPt_ctrl_1__generic_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__generic_iface() {rt.P("fixture.go:791:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxR := ctxGenCGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:797:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowPt_ctrl_1__generic_closure struct{ x, y int }

func ctrl_1__generic_closure() {rt.P("fixture.go:807:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxR := ctxGenCGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:813:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:816:13 func-lit")
		s := flowPt_ctrl_1__generic_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowPt_ctrl_1__iface_call struct{ x, y int }

func ctxCallCIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:832:6 ctxCallCIfaceCallIn")
	s := flowPt_ctrl_1__iface_call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxRunnerCIfaceCall interface{ Run(src int) int }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:847:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallCIfaceCallIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_call() {rt.P("fixture.go:853:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__iface_generic struct{ x, y int }

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:862:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__iface_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) int }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:878:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_generic() {rt.P("fixture.go:884:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__iface_closure struct{ x, y int }

type ctxRunnerCIfaceClosure interface{ Run(src int) int }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:897:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:899:13 func-lit")
		s := flowPt_ctrl_1__iface_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__iface_closure() {rt.P("fixture.go:913:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__closure_call struct{ x, y int }

func ctxCallCClosureCallIn(ctxSrc int) int {rt.P("fixture.go:922:6 ctxCallCClosureCallIn")
	s := flowPt_ctrl_1__closure_call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__closure_call() {rt.P("fixture.go:933:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:935:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallCClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__closure_generic struct{ x, y int }

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:946:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__closure_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__closure_generic() {rt.P("fixture.go:958:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:960:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenCClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__closure_iface struct{ x, y int }

type ctxRunnerCClosureIfaceIn interface{ Run(src int) int }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:975:31 ctxImplCClosureIfaceIn.Run")
	s := flowPt_ctrl_1__closure_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__closure_iface() {rt.P("fixture.go:986:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:988:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__field_closure struct{ x, y int }

type ctxBoxCFieldClosure struct{ f int }

func (ctxB *ctxBoxCFieldClosure) Run(ctxArg int) {rt.P("fixture.go:1002:34 ctxBoxCFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1004:13 func-lit")
		s := flowPt_ctrl_1__field_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func ctrl_1__field_closure() {rt.P("fixture.go:1018:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_ctrl_1__closure_field struct{ x, y int }

type ctxBoxCClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxCClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1030:38 ctxBoxCClosureFieldIn.Run")
	s := flowPt_ctrl_1__closure_field{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxBIn.f = r
}

func ctrl_1__closure_field() {rt.P("fixture.go:1041:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1043:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__field_iface struct{ x, y int }

type ctxRunnerCFieldIfaceIn interface{ Run(src int) int }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1060:29 ctxImplCFieldIfaceIn.Run")
	s := flowPt_ctrl_1__field_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxBoxCFieldIface struct{ f int }

func (ctxB *ctxBoxCFieldIface) Run(ctxArg int) {rt.P("fixture.go:1073:32 ctxBoxCFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func ctrl_1__field_iface() {rt.P("fixture.go:1080:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_ctrl_1__iface_field struct{ x, y int }

type ctxBoxCIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxCIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1092:36 ctxBoxCIfaceFieldIn.Run")
	s := flowPt_ctrl_1__iface_field{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxBIn.f = r
}

type ctxRunnerCIfaceField interface{ Run(src int) int }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) int {rt.P("fixture.go:1107:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func ctrl_1__iface_field() {rt.P("fixture.go:1115:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__ref_closure struct{ x, y int }

func ctxOutCRefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:1124:6 ctxOutCRefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1126:13 func-lit")
		s := flowPt_ctrl_1__ref_closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1140:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__closure_ref struct{ x, y int }

func ctxOutCClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1150:6 ctxOutCClosureRefIn")
	s := flowPt_ctrl_1__closure_ref{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	*ctxOIn = r
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1161:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1163:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutCClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__ref_iface struct{ x, y int }

type ctxRunnerCRefIfaceIn interface{ Run(src int) int }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1180:27 ctxImplCRefIfaceIn.Run")
	s := flowPt_ctrl_1__ref_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctxOutCRefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:1191:6 ctxOutCRefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1198:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__iface_ref struct{ x, y int }

func ctxOutCIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1208:6 ctxOutCIfaceRefIn")
	s := flowPt_ctrl_1__iface_ref{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	*ctxOIn = r
}

type ctxRunnerCIfaceRef interface{ Run(src int) int }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:1223:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutCIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1231:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__closure_closure struct{ x, y int }

func ctrl_1__closure_closure() {rt.P("fixture.go:1240:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1242:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:1244:14 func-lit")
			s := flowPt_ctrl_1__closure_closure{x: 10, y: 20}
			u := ctxSrc
			_ = u
			r := s.x
			if rt.D() {
				r = s.y
			}
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__iface_iface struct{ x, y int }

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) int }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1267:29 ctxImplCIfaceIfaceIn.Run")
	s := flowPt_ctrl_1__iface_iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type ctxRunnerCIfaceIface interface{ Run(src int) int }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:1282:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1289:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__generic_generic struct{ x, y int }

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1298:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := flowPt_ctrl_1__generic_generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1310:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxR := ctxGenCGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1316:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenCGenericGenericIn(ctxSIn)
	return ctxRIn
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
}
