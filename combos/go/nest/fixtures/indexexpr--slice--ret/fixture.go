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
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctxCallECallGeneric(ctxArg int) int {rt.P("fixture.go:26:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenECallGenericIn(ctxSIn)
	return ctxRIn
}

func flow_slice_elem__call_generic() {rt.P("fixture.go:32:6 flow_slice_elem__call_generic")
	ctxS := source()
	ctxR := ctxCallECallGeneric(ctxS)
	sink(ctxR)
}

type ctxRunnerECallIfaceIn interface{ Run(src int) int }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:42:28 ctxImplECallIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctxCallECallIface(ctxArg int) int {rt.P("fixture.go:54:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_slice_elem__call_iface() {rt.P("fixture.go:61:6 flow_slice_elem__call_iface")
	ctxS := source()
	ctxR := ctxCallECallIface(ctxS)
	sink(ctxR)
}

func ctxCallECallClosure(ctxArg int) int {rt.P("fixture.go:67:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:69:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_slice_elem__call_closure() {rt.P("fixture.go:84:6 flow_slice_elem__call_closure")
	ctxS := source()
	ctxR := ctxCallECallClosure(ctxS)
	sink(ctxR)
}

func ctxCallEGenericCallIn(ctxSrc int) int {rt.P("fixture.go:90:6 ctxCallEGenericCallIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__generic_call() {rt.P("fixture.go:102:6 flow_slice_elem__generic_call")
	ctxS := source()
	ctxR := ctxGenEGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:108:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallEGenericCallIn(ctxSIn)
	return ctxRIn
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) int }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:119:31 ctxImplEGenericIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__generic_iface() {rt.P("fixture.go:131:6 flow_slice_elem__generic_iface")
	ctxS := source()
	ctxR := ctxGenEGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:137:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_slice_elem__generic_closure() {rt.P("fixture.go:145:6 flow_slice_elem__generic_closure")
	ctxS := source()
	ctxR := ctxGenEGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:151:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:154:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctxCallEIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:169:6 ctxCallEIfaceCallIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxRunnerEIfaceCall interface{ Run(src int) int }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:185:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallEIfaceCallIn(ctxSIn)
	return ctxRIn
}

func flow_slice_elem__iface_call() {rt.P("fixture.go:191:6 flow_slice_elem__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:198:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) int }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:215:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenEIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func flow_slice_elem__iface_generic() {rt.P("fixture.go:221:6 flow_slice_elem__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxRunnerEIfaceClosure interface{ Run(src int) int }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:232:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:234:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_slice_elem__iface_closure() {rt.P("fixture.go:249:6 flow_slice_elem__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxCallEClosureCallIn(ctxSrc int) int {rt.P("fixture.go:256:6 ctxCallEClosureCallIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__closure_call() {rt.P("fixture.go:268:6 flow_slice_elem__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:270:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallEClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:279:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__closure_generic() {rt.P("fixture.go:292:6 flow_slice_elem__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:294:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenEClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) int }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:307:31 ctxImplEClosureIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__closure_iface() {rt.P("fixture.go:319:6 flow_slice_elem__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:321:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxBoxEFieldClosure struct{ f int }

func (ctxB *ctxBoxEFieldClosure) Run(ctxArg int) {rt.P("fixture.go:333:34 ctxBoxEFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:335:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func flow_slice_elem__field_closure() {rt.P("fixture.go:350:6 flow_slice_elem__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxEClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxEClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:360:38 ctxBoxEClosureFieldIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	ctxBIn.f = r
}

func flow_slice_elem__closure_field() {rt.P("fixture.go:372:6 flow_slice_elem__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:374:11 func-lit")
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

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:389:29 ctxImplEFieldIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxBoxEFieldIface struct{ f int }

func (ctxB *ctxBoxEFieldIface) Run(ctxArg int) {rt.P("fixture.go:403:32 ctxBoxEFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func flow_slice_elem__field_iface() {rt.P("fixture.go:410:6 flow_slice_elem__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxEIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxEIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:420:36 ctxBoxEIfaceFieldIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	ctxBIn.f = r
}

type ctxRunnerEIfaceField interface{ Run(src int) int }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) int {rt.P("fixture.go:436:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func flow_slice_elem__iface_field() {rt.P("fixture.go:444:6 flow_slice_elem__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxOutERefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:451:6 ctxOutERefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:453:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func flow_slice_elem__ref_closure() {rt.P("fixture.go:468:6 flow_slice_elem__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutERefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutEClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:476:6 ctxOutEClosureRefIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	*ctxOIn = r
}

func flow_slice_elem__closure_ref() {rt.P("fixture.go:488:6 flow_slice_elem__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:490:11 func-lit")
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

func (ctxImplERefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:505:27 ctxImplERefIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctxOutERefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:517:6 ctxOutERefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func flow_slice_elem__ref_iface() {rt.P("fixture.go:524:6 flow_slice_elem__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutERefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutEIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:532:6 ctxOutEIfaceRefIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	*ctxOIn = r
}

type ctxRunnerEIfaceRef interface{ Run(src int) int }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:548:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutEIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func flow_slice_elem__iface_ref() {rt.P("fixture.go:556:6 flow_slice_elem__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_slice_elem__closure_closure() {rt.P("fixture.go:563:6 flow_slice_elem__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:565:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:567:14 func-lit")
			s := []int{ctxSrc, -5}
			i := 20 & 1
			u := 30
			_ = u
			r := s[0]
			if rt.D() {
				r = s[i]
			}
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) int }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:589:29 ctxImplEIfaceIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxRunnerEIfaceIface interface{ Run(src int) int }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:605:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_slice_elem__iface_iface() {rt.P("fixture.go:612:6 flow_slice_elem__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:619:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__generic_generic() {rt.P("fixture.go:632:6 flow_slice_elem__generic_generic")
	ctxS := source()
	ctxR := ctxGenEGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:638:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenEGenericGenericIn(ctxSIn)
	return ctxRIn
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:645:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctxCallCCallGeneric(ctxArg int) int {rt.P("fixture.go:658:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCCallGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__call_generic() {rt.P("fixture.go:664:6 ctrl_1__call_generic")
	ctxS := source()
	ctxR := ctxCallCCallGeneric(ctxS)
	sink(ctxR)
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) int }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:674:28 ctxImplCCallIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctxCallCCallIface(ctxArg int) int {rt.P("fixture.go:686:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__call_iface() {rt.P("fixture.go:693:6 ctrl_1__call_iface")
	ctxS := source()
	ctxR := ctxCallCCallIface(ctxS)
	sink(ctxR)
}

func ctxCallCCallClosure(ctxArg int) int {rt.P("fixture.go:699:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:701:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__call_closure() {rt.P("fixture.go:716:6 ctrl_1__call_closure")
	ctxS := source()
	ctxR := ctxCallCCallClosure(ctxS)
	sink(ctxR)
}

func ctxCallCGenericCallIn(ctxSrc int) int {rt.P("fixture.go:722:6 ctxCallCGenericCallIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__generic_call() {rt.P("fixture.go:734:6 ctrl_1__generic_call")
	ctxS := source()
	ctxR := ctxGenCGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:740:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallCGenericCallIn(ctxSIn)
	return ctxRIn
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) int }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:751:31 ctxImplCGenericIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__generic_iface() {rt.P("fixture.go:763:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxR := ctxGenCGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:769:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__generic_closure() {rt.P("fixture.go:777:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxR := ctxGenCGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:783:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:786:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctxCallCIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:801:6 ctxCallCIfaceCallIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxRunnerCIfaceCall interface{ Run(src int) int }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:817:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallCIfaceCallIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_call() {rt.P("fixture.go:823:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:830:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) int }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:847:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_generic() {rt.P("fixture.go:853:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxRunnerCIfaceClosure interface{ Run(src int) int }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:864:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:866:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__iface_closure() {rt.P("fixture.go:881:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxCallCClosureCallIn(ctxSrc int) int {rt.P("fixture.go:888:6 ctxCallCClosureCallIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__closure_call() {rt.P("fixture.go:900:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:902:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallCClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:911:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__closure_generic() {rt.P("fixture.go:924:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:926:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenCClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) int }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:939:31 ctxImplCClosureIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__closure_iface() {rt.P("fixture.go:951:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:953:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxBoxCFieldClosure struct{ f int }

func (ctxB *ctxBoxCFieldClosure) Run(ctxArg int) {rt.P("fixture.go:965:34 ctxBoxCFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:967:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func ctrl_1__field_closure() {rt.P("fixture.go:982:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxCClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxCClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:992:38 ctxBoxCClosureFieldIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	ctxBIn.f = r
}

func ctrl_1__closure_field() {rt.P("fixture.go:1004:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1006:11 func-lit")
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

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1021:29 ctxImplCFieldIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxBoxCFieldIface struct{ f int }

func (ctxB *ctxBoxCFieldIface) Run(ctxArg int) {rt.P("fixture.go:1035:32 ctxBoxCFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func ctrl_1__field_iface() {rt.P("fixture.go:1042:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctxBoxCIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxCIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1052:36 ctxBoxCIfaceFieldIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	ctxBIn.f = r
}

type ctxRunnerCIfaceField interface{ Run(src int) int }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) int {rt.P("fixture.go:1068:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func ctrl_1__iface_field() {rt.P("fixture.go:1076:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxOutCRefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:1083:6 ctxOutCRefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1085:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1100:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutCClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1108:6 ctxOutCClosureRefIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	*ctxOIn = r
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1120:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1122:11 func-lit")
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

func (ctxImplCRefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1137:27 ctxImplCRefIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctxOutCRefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:1149:6 ctxOutCRefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1156:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxOutCIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1164:6 ctxOutCIfaceRefIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	*ctxOIn = r
}

type ctxRunnerCIfaceRef interface{ Run(src int) int }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:1180:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutCIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1188:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1195:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1197:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:1199:14 func-lit")
			s := []int{10, -5}
			i := 20 & 1
			u := ctxSrc
			_ = u
			r := s[0]
			if rt.D() {
				r = s[i]
			}
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) int }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1221:29 ctxImplCIfaceIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

type ctxRunnerCIfaceIface interface{ Run(src int) int }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:1237:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1244:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1251:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1264:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxR := ctxGenCGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1270:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenCGenericGenericIn(ctxSIn)
	return ctxRIn
}

var flowVariants = map[string]func(){
	"flow_slice_elem__call_generic": flow_slice_elem__call_generic,
	"flow_slice_elem__call_iface": flow_slice_elem__call_iface,
	"flow_slice_elem__call_closure": flow_slice_elem__call_closure,
	"flow_slice_elem__generic_call": flow_slice_elem__generic_call,
	"flow_slice_elem__generic_iface": flow_slice_elem__generic_iface,
	"flow_slice_elem__generic_closure": flow_slice_elem__generic_closure,
	"flow_slice_elem__iface_call": flow_slice_elem__iface_call,
	"flow_slice_elem__iface_generic": flow_slice_elem__iface_generic,
	"flow_slice_elem__iface_closure": flow_slice_elem__iface_closure,
	"flow_slice_elem__closure_call": flow_slice_elem__closure_call,
	"flow_slice_elem__closure_generic": flow_slice_elem__closure_generic,
	"flow_slice_elem__closure_iface": flow_slice_elem__closure_iface,
	"flow_slice_elem__field_closure": flow_slice_elem__field_closure,
	"flow_slice_elem__closure_field": flow_slice_elem__closure_field,
	"flow_slice_elem__field_iface": flow_slice_elem__field_iface,
	"flow_slice_elem__iface_field": flow_slice_elem__iface_field,
	"flow_slice_elem__ref_closure": flow_slice_elem__ref_closure,
	"flow_slice_elem__closure_ref": flow_slice_elem__closure_ref,
	"flow_slice_elem__ref_iface": flow_slice_elem__ref_iface,
	"flow_slice_elem__iface_ref": flow_slice_elem__iface_ref,
	"flow_slice_elem__closure_closure": flow_slice_elem__closure_closure,
	"flow_slice_elem__iface_iface": flow_slice_elem__iface_iface,
	"flow_slice_elem__generic_generic": flow_slice_elem__generic_generic,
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
