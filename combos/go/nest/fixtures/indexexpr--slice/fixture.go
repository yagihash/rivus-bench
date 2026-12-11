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
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:26:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_slice_elem__call_generic() {rt.P("fixture.go:31:6 flow_slice_elem__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:40:28 ctxImplECallIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:52:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_elem__call_iface() {rt.P("fixture.go:58:6 flow_slice_elem__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:63:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:65:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func flow_slice_elem__call_closure() {rt.P("fixture.go:79:6 flow_slice_elem__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:84:6 ctxCallEGenericCallIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__generic_call() {rt.P("fixture.go:96:6 flow_slice_elem__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:101:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:111:31 ctxImplEGenericIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__generic_iface() {rt.P("fixture.go:123:6 flow_slice_elem__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:128:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_elem__generic_closure() {rt.P("fixture.go:135:6 flow_slice_elem__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:140:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:143:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:157:6 ctxCallEIfaceCallIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:173:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_slice_elem__iface_call() {rt.P("fixture.go:178:6 flow_slice_elem__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:184:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:201:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_slice_elem__iface_generic() {rt.P("fixture.go:206:6 flow_slice_elem__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:216:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:218:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func flow_slice_elem__iface_closure() {rt.P("fixture.go:232:6 flow_slice_elem__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:238:6 ctxCallEClosureCallIn")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__closure_call() {rt.P("fixture.go:250:6 flow_slice_elem__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:252:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:259:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__closure_generic() {rt.P("fixture.go:272:6 flow_slice_elem__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:274:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:285:31 ctxImplEClosureIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__closure_iface() {rt.P("fixture.go:297:6 flow_slice_elem__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:299:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxEFieldClosure struct{ f int }

func flow_slice_elem__field_closure() {rt.P("fixture.go:309:6 flow_slice_elem__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:315:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_slice_elem__closure_field() {rt.P("fixture.go:331:6 flow_slice_elem__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:333:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:355:29 ctxImplEFieldIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxBoxEFieldIface struct{ f int }

func flow_slice_elem__field_iface() {rt.P("fixture.go:369:6 flow_slice_elem__field_iface")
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

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:385:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__iface_field() {rt.P("fixture.go:401:6 flow_slice_elem__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:407:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_slice_elem__ref_closure() {rt.P("fixture.go:411:6 flow_slice_elem__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:417:13 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:431:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_slice_elem__closure_ref() {rt.P("fixture.go:435:6 flow_slice_elem__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:437:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:459:27 ctxImplERefIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:471:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_slice_elem__ref_iface() {rt.P("fixture.go:475:6 flow_slice_elem__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:485:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:493:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__iface_ref() {rt.P("fixture.go:509:6 flow_slice_elem__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_slice_elem__closure_closure() {rt.P("fixture.go:515:6 flow_slice_elem__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:517:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:519:14 func-lit")
			s := []int{ctxSrc, -5}
			i := 20 & 1
			u := 30
			_ = u
			r := s[0]
			if rt.D() {
				r = s[i]
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:539:29 ctxImplEIfaceIfaceIn.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:555:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_elem__iface_iface() {rt.P("fixture.go:561:6 flow_slice_elem__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:567:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__generic_generic() {rt.P("fixture.go:580:6 flow_slice_elem__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:585:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:591:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:604:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:609:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:618:28 ctxImplCCallIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxCallCCallIface(ctxArg int) {rt.P("fixture.go:630:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__call_iface() {rt.P("fixture.go:636:6 ctrl_1__call_iface")
	ctxS := source()
	ctxCallCCallIface(ctxS)
}

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:641:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:643:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:657:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:662:6 ctxCallCGenericCallIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__generic_call() {rt.P("fixture.go:674:6 ctrl_1__generic_call")
	ctxS := source()
	ctxGenCGenericCall(ctxS)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:679:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallCGenericCallIn(ctxSIn)
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:689:31 ctxImplCGenericIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__generic_iface() {rt.P("fixture.go:701:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxGenCGenericIface(ctxS)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:706:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__generic_closure() {rt.P("fixture.go:713:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:718:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:721:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:735:6 ctxCallCIfaceCallIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxRunnerCIfaceCall interface{ Run(src int) }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) {rt.P("fixture.go:751:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallCIfaceCallIn(ctxSIn)
}

func ctrl_1__iface_call() {rt.P("fixture.go:756:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:762:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:779:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenCIfaceGenericIn(ctxSIn)
}

func ctrl_1__iface_generic() {rt.P("fixture.go:784:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:794:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:796:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:810:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:816:6 ctxCallCClosureCallIn")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__closure_call() {rt.P("fixture.go:828:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:830:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:837:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:850:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:852:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:863:31 ctxImplCClosureIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__closure_iface() {rt.P("fixture.go:875:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:877:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:887:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:893:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:909:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:911:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:933:29 ctxImplCFieldIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxBoxCFieldIface struct{ f int }

func ctrl_1__field_iface() {rt.P("fixture.go:947:6 ctrl_1__field_iface")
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

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:963:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__iface_field() {rt.P("fixture.go:979:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:985:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:989:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:995:13 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxClIn()
}

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1009:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1013:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1015:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1037:27 ctxImplCRefIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxStoreCRefIface(ctxP *int, ctxV int) {rt.P("fixture.go:1049:6 ctxStoreCRefIface")
	*ctxP = ctxV
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1053:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1063:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:1071:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1087:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1093:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1095:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1097:14 func-lit")
			s := []int{10, -5}
			i := 20 & 1
			u := ctxSrc
			_ = u
			r := s[0]
			if rt.D() {
				r = s[i]
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1117:29 ctxImplCIfaceIfaceIn.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

type ctxRunnerCIfaceIface interface{ Run(src int) }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) {rt.P("fixture.go:1133:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1139:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1145:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1158:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxGenCGenericGeneric(ctxS)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:1163:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenCGenericGenericIn(ctxSIn)
}

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1169:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1182:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_slice_elem_string__call_generic() {rt.P("fixture.go:1187:6 flow_slice_elem_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1196:29 ctxImplSECallIfaceIn.Run")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1208:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_elem_string__call_iface() {rt.P("fixture.go:1214:6 flow_slice_elem_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1219:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1221:13 func-lit")
		s := []string{ctxSrc, "mark"}
		i := 20 & 1
		u := "c30"
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_slice_elem_string__call_closure() {rt.P("fixture.go:1235:6 flow_slice_elem_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1240:6 ctxCallSEGenericCallIn")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__generic_call() {rt.P("fixture.go:1252:6 flow_slice_elem_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1257:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1267:32 ctxImplSEGenericIfaceIn.Run")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__generic_iface() {rt.P("fixture.go:1279:6 flow_slice_elem_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1284:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_elem_string__generic_closure() {rt.P("fixture.go:1291:6 flow_slice_elem_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1296:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1299:13 func-lit")
		s := []string{ctxSrc, "mark"}
		i := 20 & 1
		u := "c30"
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1313:6 ctxCallSEIfaceCallIn")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1329:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_slice_elem_string__iface_call() {rt.P("fixture.go:1334:6 flow_slice_elem_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1340:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1357:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_slice_elem_string__iface_generic() {rt.P("fixture.go:1362:6 flow_slice_elem_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1372:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1374:13 func-lit")
		s := []string{ctxSrc, "mark"}
		i := 20 & 1
		u := "c30"
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_slice_elem_string__iface_closure() {rt.P("fixture.go:1388:6 flow_slice_elem_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1394:6 ctxCallSEClosureCallIn")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__closure_call() {rt.P("fixture.go:1406:6 flow_slice_elem_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1408:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1415:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__closure_generic() {rt.P("fixture.go:1428:6 flow_slice_elem_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1430:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1441:32 ctxImplSEClosureIfaceIn.Run")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__closure_iface() {rt.P("fixture.go:1453:6 flow_slice_elem_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1455:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_slice_elem_string__field_closure() {rt.P("fixture.go:1465:6 flow_slice_elem_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1471:13 func-lit")
		s := []string{ctxSrc, "mark"}
		i := 20 & 1
		u := "c30"
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_slice_elem_string__closure_field() {rt.P("fixture.go:1487:6 flow_slice_elem_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1489:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []string{ctxSrc, "mark"}
		i := 20 & 1
		u := "c30"
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1511:30 ctxImplSEFieldIfaceIn.Run")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_slice_elem_string__field_iface() {rt.P("fixture.go:1525:6 flow_slice_elem_string__field_iface")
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

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1541:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__iface_field() {rt.P("fixture.go:1557:6 flow_slice_elem_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1563:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_slice_elem_string__ref_closure() {rt.P("fixture.go:1567:6 flow_slice_elem_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1573:13 func-lit")
		s := []string{ctxSrc, "mark"}
		i := 20 & 1
		u := "c30"
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1587:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_slice_elem_string__closure_ref() {rt.P("fixture.go:1591:6 flow_slice_elem_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1593:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []string{ctxSrc, "mark"}
		i := 20 & 1
		u := "c30"
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1615:28 ctxImplSERefIfaceIn.Run")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1627:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_slice_elem_string__ref_iface() {rt.P("fixture.go:1631:6 flow_slice_elem_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1641:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1649:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__iface_ref() {rt.P("fixture.go:1665:6 flow_slice_elem_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_slice_elem_string__closure_closure() {rt.P("fixture.go:1671:6 flow_slice_elem_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1673:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1675:14 func-lit")
			s := []string{ctxSrc, "mark"}
			i := 20 & 1
			u := "c30"
			_ = u
			r := s[0]
			if rt.D() {
				r = s[i]
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1695:30 ctxImplSEIfaceIfaceIn.Run")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:1711:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_elem_string__iface_iface() {rt.P("fixture.go:1717:6 flow_slice_elem_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1723:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func flow_slice_elem_string__generic_generic() {rt.P("fixture.go:1736:6 flow_slice_elem_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1741:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1747:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:1760:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:1765:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1774:29 ctxImplSCCallIfaceIn.Run")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctxCallSCCallIface(ctxArg string) {rt.P("fixture.go:1786:6 ctxCallSCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCCallIfaceIn = ctxImplSCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__call_iface() {rt.P("fixture.go:1792:6 ctrl_2__call_iface")
	ctxS := sourceString()
	ctxCallSCCallIface(ctxS)
}

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:1797:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1799:13 func-lit")
		s := []string{"c10", "mark"}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:1813:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:1818:6 ctxCallSCGenericCallIn")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__generic_call() {rt.P("fixture.go:1830:6 ctrl_2__generic_call")
	ctxS := sourceString()
	ctxGenSCGenericCall(ctxS)
}

func ctxGenSCGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1835:6 ctxGenSCGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSCGenericCallIn(ctxSIn)
}

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1845:32 ctxImplSCGenericIfaceIn.Run")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__generic_iface() {rt.P("fixture.go:1857:6 ctrl_2__generic_iface")
	ctxS := sourceString()
	ctxGenSCGenericIface(ctxS)
}

func ctxGenSCGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1862:6 ctxGenSCGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCGenericIfaceIn = ctxImplSCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__generic_closure() {rt.P("fixture.go:1869:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1874:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1877:13 func-lit")
		s := []string{"c10", "mark"}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1891:6 ctxCallSCIfaceCallIn")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxRunnerSCIfaceCall interface{ Run(src string) }

type ctxImplSCIfaceCall struct{}

func (ctxImplSCIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1907:27 ctxImplSCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSCIfaceCallIn(ctxSIn)
}

func ctrl_2__iface_call() {rt.P("fixture.go:1912:6 ctrl_2__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceCall = ctxImplSCIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1918:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxRunnerSCIfaceGeneric interface{ Run(src string) }

type ctxImplSCIfaceGeneric struct{}

func (ctxImplSCIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1935:30 ctxImplSCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSCIfaceGenericIn(ctxSIn)
}

func ctrl_2__iface_generic() {rt.P("fixture.go:1940:6 ctrl_2__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceGeneric = ctxImplSCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1950:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1952:13 func-lit")
		s := []string{"c10", "mark"}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:1966:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:1972:6 ctxCallSCClosureCallIn")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__closure_call() {rt.P("fixture.go:1984:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1986:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1993:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:2006:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2008:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2019:32 ctxImplSCClosureIfaceIn.Run")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__closure_iface() {rt.P("fixture.go:2031:6 ctrl_2__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2033:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSCClosureIfaceIn = ctxImplSCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:2043:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2049:13 func-lit")
		s := []string{"c10", "mark"}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:2065:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2067:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []string{"c10", "mark"}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2089:30 ctxImplSCFieldIfaceIn.Run")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxBoxSCFieldIface struct{ f string }

func ctrl_2__field_iface() {rt.P("fixture.go:2103:6 ctrl_2__field_iface")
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

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2119:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2135:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2141:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:2145:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2151:13 func-lit")
		s := []string{"c10", "mark"}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2165:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:2169:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2171:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []string{"c10", "mark"}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2193:28 ctxImplSCRefIfaceIn.Run")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctxStoreSCRefIface(ctxP *string, ctxV string) {rt.P("fixture.go:2205:6 ctxStoreSCRefIface")
	*ctxP = ctxV
}

func ctrl_2__ref_iface() {rt.P("fixture.go:2209:6 ctrl_2__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCRefIfaceIn = ctxImplSCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2219:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:2227:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:2243:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_2__closure_closure() {rt.P("fixture.go:2249:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2251:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2253:14 func-lit")
			s := []string{"c10", "mark"}
			i := 20 & 1
			u := ctxSrc
			_ = u
			r := s[0]
			if rt.D() {
				r = s[i]
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2273:30 ctxImplSCIfaceIfaceIn.Run")
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

type ctxRunnerSCIfaceIface interface{ Run(src string) }

type ctxImplSCIfaceIface struct{}

func (ctxImplSCIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2289:28 ctxImplSCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCIfaceIfaceIn = ctxImplSCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__iface_iface() {rt.P("fixture.go:2295:6 ctrl_2__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceIface = ctxImplSCIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2301:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", "mark"}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func ctrl_2__generic_generic() {rt.P("fixture.go:2314:6 ctrl_2__generic_generic")
	ctxS := sourceString()
	ctxGenSCGenericGeneric(ctxS)
}

func ctxGenSCGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2319:6 ctxGenSCGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSCGenericGenericIn(ctxSIn)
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
	"flow_slice_elem_string__call_generic": flow_slice_elem_string__call_generic,
	"flow_slice_elem_string__call_iface": flow_slice_elem_string__call_iface,
	"flow_slice_elem_string__call_closure": flow_slice_elem_string__call_closure,
	"flow_slice_elem_string__generic_call": flow_slice_elem_string__generic_call,
	"flow_slice_elem_string__generic_iface": flow_slice_elem_string__generic_iface,
	"flow_slice_elem_string__generic_closure": flow_slice_elem_string__generic_closure,
	"flow_slice_elem_string__iface_call": flow_slice_elem_string__iface_call,
	"flow_slice_elem_string__iface_generic": flow_slice_elem_string__iface_generic,
	"flow_slice_elem_string__iface_closure": flow_slice_elem_string__iface_closure,
	"flow_slice_elem_string__closure_call": flow_slice_elem_string__closure_call,
	"flow_slice_elem_string__closure_generic": flow_slice_elem_string__closure_generic,
	"flow_slice_elem_string__closure_iface": flow_slice_elem_string__closure_iface,
	"flow_slice_elem_string__field_closure": flow_slice_elem_string__field_closure,
	"flow_slice_elem_string__closure_field": flow_slice_elem_string__closure_field,
	"flow_slice_elem_string__field_iface": flow_slice_elem_string__field_iface,
	"flow_slice_elem_string__iface_field": flow_slice_elem_string__iface_field,
	"flow_slice_elem_string__ref_closure": flow_slice_elem_string__ref_closure,
	"flow_slice_elem_string__closure_ref": flow_slice_elem_string__closure_ref,
	"flow_slice_elem_string__ref_iface": flow_slice_elem_string__ref_iface,
	"flow_slice_elem_string__iface_ref": flow_slice_elem_string__iface_ref,
	"flow_slice_elem_string__closure_closure": flow_slice_elem_string__closure_closure,
	"flow_slice_elem_string__iface_iface": flow_slice_elem_string__iface_iface,
	"flow_slice_elem_string__generic_generic": flow_slice_elem_string__generic_generic,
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
