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
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:27:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_slice_first__call_generic() {rt.P("fixture.go:32:6 flow_slice_first__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:41:28 ctxImplECallIfaceIn.Run")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:54:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_first__call_iface() {rt.P("fixture.go:60:6 flow_slice_first__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:65:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:67:13 func-lit")
		s := []int{ctxSrc, 20}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

func flow_slice_first__call_closure() {rt.P("fixture.go:82:6 flow_slice_first__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:87:6 ctxCallEGenericCallIn")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__generic_call() {rt.P("fixture.go:100:6 flow_slice_first__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:105:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:115:31 ctxImplEGenericIfaceIn.Run")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__generic_iface() {rt.P("fixture.go:128:6 flow_slice_first__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:133:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_first__generic_closure() {rt.P("fixture.go:140:6 flow_slice_first__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:145:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:148:13 func-lit")
		s := []int{ctxSrc, 20}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:163:6 ctxCallEIfaceCallIn")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:180:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_slice_first__iface_call() {rt.P("fixture.go:185:6 flow_slice_first__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:191:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:209:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_slice_first__iface_generic() {rt.P("fixture.go:214:6 flow_slice_first__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:224:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:226:13 func-lit")
		s := []int{ctxSrc, 20}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

func flow_slice_first__iface_closure() {rt.P("fixture.go:241:6 flow_slice_first__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:247:6 ctxCallEClosureCallIn")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__closure_call() {rt.P("fixture.go:260:6 flow_slice_first__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:262:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:269:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__closure_generic() {rt.P("fixture.go:283:6 flow_slice_first__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:285:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:296:31 ctxImplEClosureIfaceIn.Run")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__closure_iface() {rt.P("fixture.go:309:6 flow_slice_first__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:311:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxEFieldClosure struct{ f int }

func flow_slice_first__field_closure() {rt.P("fixture.go:321:6 flow_slice_first__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:327:13 func-lit")
		s := []int{ctxSrc, 20}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_slice_first__closure_field() {rt.P("fixture.go:344:6 flow_slice_first__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:346:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []int{ctxSrc, 20}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:369:29 ctxImplEFieldIfaceIn.Run")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

type ctxBoxEFieldIface struct{ f int }

func flow_slice_first__field_iface() {rt.P("fixture.go:384:6 flow_slice_first__field_iface")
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

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:400:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__iface_field() {rt.P("fixture.go:417:6 flow_slice_first__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:423:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_slice_first__ref_closure() {rt.P("fixture.go:427:6 flow_slice_first__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:433:13 func-lit")
		s := []int{ctxSrc, 20}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:448:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_slice_first__closure_ref() {rt.P("fixture.go:452:6 flow_slice_first__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:454:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []int{ctxSrc, 20}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:477:27 ctxImplERefIfaceIn.Run")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:490:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_slice_first__ref_iface() {rt.P("fixture.go:494:6 flow_slice_first__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:504:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:512:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__iface_ref() {rt.P("fixture.go:529:6 flow_slice_first__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_slice_first__closure_closure() {rt.P("fixture.go:535:6 flow_slice_first__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:537:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:539:14 func-lit")
			s := []int{ctxSrc, 20}
			c := 30
			r := 0
			for i, v := range s {
				if i == 0 {
					s[1] = c
				}
				r += v
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:560:29 ctxImplEIfaceIfaceIn.Run")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func flow_slice_first__iface_iface() {rt.P("fixture.go:583:6 flow_slice_first__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:589:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first__generic_generic() {rt.P("fixture.go:603:6 flow_slice_first__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:608:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:614:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:642:28 ctxImplCCallIfaceIn.Run")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:666:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:668:13 func-lit")
		s := []int{10, ctxSrc}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:683:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:688:6 ctxCallCGenericCallIn")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:716:31 ctxImplCGenericIfaceIn.Run")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctrl_1__generic_closure() {rt.P("fixture.go:741:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:746:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:749:13 func-lit")
		s := []int{10, ctxSrc}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:764:6 ctxCallCIfaceCallIn")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:792:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:825:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:827:13 func-lit")
		s := []int{10, ctxSrc}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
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

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:848:6 ctxCallCClosureCallIn")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:870:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:897:31 ctxImplCClosureIfaceIn.Run")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:922:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:928:13 func-lit")
		s := []int{10, ctxSrc}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:945:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:947:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []int{10, ctxSrc}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:970:29 ctxImplCFieldIfaceIn.Run")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxBoxCIfaceFieldIn struct{ f int }

type ctxRunnerCIfaceField interface{ Run(src int) }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:1001:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__iface_field() {rt.P("fixture.go:1018:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:1024:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1028:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1034:13 func-lit")
		s := []int{10, ctxSrc}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxClIn()
}

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1049:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1053:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1055:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []int{10, ctxSrc}
		c := 30
		r := 0
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1078:27 ctxImplCRefIfaceIn.Run")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1105:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:1113:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1130:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1136:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1138:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1140:14 func-lit")
			s := []int{10, ctxSrc}
			c := 30
			r := 0
			for i, v := range s {
				if i == 0 {
					s[1] = c
				}
				r += v
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1161:29 ctxImplCIfaceIfaceIn.Run")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1190:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1215:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1229:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_slice_first_string__call_generic() {rt.P("fixture.go:1234:6 flow_slice_first_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1243:29 ctxImplSECallIfaceIn.Run")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1256:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_first_string__call_iface() {rt.P("fixture.go:1262:6 flow_slice_first_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1267:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1269:13 func-lit")
		s := []string{ctxSrc, "c20"}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_slice_first_string__call_closure() {rt.P("fixture.go:1284:6 flow_slice_first_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1289:6 ctxCallSEGenericCallIn")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__generic_call() {rt.P("fixture.go:1302:6 flow_slice_first_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1307:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1317:32 ctxImplSEGenericIfaceIn.Run")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__generic_iface() {rt.P("fixture.go:1330:6 flow_slice_first_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1335:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_slice_first_string__generic_closure() {rt.P("fixture.go:1342:6 flow_slice_first_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1347:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1350:13 func-lit")
		s := []string{ctxSrc, "c20"}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1365:6 ctxCallSEIfaceCallIn")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1382:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_slice_first_string__iface_call() {rt.P("fixture.go:1387:6 flow_slice_first_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1393:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1411:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_slice_first_string__iface_generic() {rt.P("fixture.go:1416:6 flow_slice_first_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1426:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1428:13 func-lit")
		s := []string{ctxSrc, "c20"}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_slice_first_string__iface_closure() {rt.P("fixture.go:1443:6 flow_slice_first_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1449:6 ctxCallSEClosureCallIn")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__closure_call() {rt.P("fixture.go:1462:6 flow_slice_first_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1464:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1471:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__closure_generic() {rt.P("fixture.go:1485:6 flow_slice_first_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1487:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1498:32 ctxImplSEClosureIfaceIn.Run")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__closure_iface() {rt.P("fixture.go:1511:6 flow_slice_first_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1513:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_slice_first_string__field_closure() {rt.P("fixture.go:1523:6 flow_slice_first_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1529:13 func-lit")
		s := []string{ctxSrc, "c20"}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_slice_first_string__closure_field() {rt.P("fixture.go:1546:6 flow_slice_first_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1548:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []string{ctxSrc, "c20"}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1571:30 ctxImplSEFieldIfaceIn.Run")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_slice_first_string__field_iface() {rt.P("fixture.go:1586:6 flow_slice_first_string__field_iface")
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

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1602:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__iface_field() {rt.P("fixture.go:1619:6 flow_slice_first_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1625:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_slice_first_string__ref_closure() {rt.P("fixture.go:1629:6 flow_slice_first_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1635:13 func-lit")
		s := []string{ctxSrc, "c20"}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1650:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_slice_first_string__closure_ref() {rt.P("fixture.go:1654:6 flow_slice_first_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1656:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []string{ctxSrc, "c20"}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1679:28 ctxImplSERefIfaceIn.Run")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1692:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_slice_first_string__ref_iface() {rt.P("fixture.go:1696:6 flow_slice_first_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1706:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1714:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__iface_ref() {rt.P("fixture.go:1731:6 flow_slice_first_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_slice_first_string__closure_closure() {rt.P("fixture.go:1737:6 flow_slice_first_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1739:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1741:14 func-lit")
			s := []string{ctxSrc, "c20"}
			c := "c30"
			r := ""
			for i, v := range s {
				if i == 0 {
					s[1] = c
				}
				r += v
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1762:30 ctxImplSEIfaceIfaceIn.Run")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func flow_slice_first_string__iface_iface() {rt.P("fixture.go:1785:6 flow_slice_first_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1791:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_first_string__generic_generic() {rt.P("fixture.go:1805:6 flow_slice_first_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1810:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1816:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1844:29 ctxImplSCCallIfaceIn.Run")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:1868:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1870:13 func-lit")
		s := []string{"c10", ctxSrc}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:1885:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:1890:6 ctxCallSCGenericCallIn")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1918:32 ctxImplSCGenericIfaceIn.Run")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctrl_2__generic_closure() {rt.P("fixture.go:1943:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1948:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1951:13 func-lit")
		s := []string{"c10", ctxSrc}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1966:6 ctxCallSCIfaceCallIn")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1994:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:2027:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2029:13 func-lit")
		s := []string{"c10", ctxSrc}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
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

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:2050:6 ctxCallSCClosureCallIn")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2072:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2099:32 ctxImplSCClosureIfaceIn.Run")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:2124:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2130:13 func-lit")
		s := []string{"c10", ctxSrc}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:2147:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2149:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		s := []string{"c10", ctxSrc}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2172:30 ctxImplSCFieldIfaceIn.Run")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

type ctxBoxSCIfaceFieldIn struct{ f string }

type ctxRunnerSCIfaceField interface{ Run(src string) }

type ctxImplSCIfaceField struct{}

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2203:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2220:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2226:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:2230:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2236:13 func-lit")
		s := []string{"c10", ctxSrc}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2251:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:2255:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2257:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		s := []string{"c10", ctxSrc}
		c := "c30"
		r := ""
		for i, v := range s {
			if i == 0 {
				s[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2280:28 ctxImplSCRefIfaceIn.Run")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2307:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:2315:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:2332:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_2__closure_closure() {rt.P("fixture.go:2338:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2340:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2342:14 func-lit")
			s := []string{"c10", ctxSrc}
			c := "c30"
			r := ""
			for i, v := range s {
				if i == 0 {
					s[1] = c
				}
				r += v
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2363:30 ctxImplSCIfaceIfaceIn.Run")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2392:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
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
	"flow_slice_first__call_generic": flow_slice_first__call_generic,
	"flow_slice_first__call_iface": flow_slice_first__call_iface,
	"flow_slice_first__call_closure": flow_slice_first__call_closure,
	"flow_slice_first__generic_call": flow_slice_first__generic_call,
	"flow_slice_first__generic_iface": flow_slice_first__generic_iface,
	"flow_slice_first__generic_closure": flow_slice_first__generic_closure,
	"flow_slice_first__iface_call": flow_slice_first__iface_call,
	"flow_slice_first__iface_generic": flow_slice_first__iface_generic,
	"flow_slice_first__iface_closure": flow_slice_first__iface_closure,
	"flow_slice_first__closure_call": flow_slice_first__closure_call,
	"flow_slice_first__closure_generic": flow_slice_first__closure_generic,
	"flow_slice_first__closure_iface": flow_slice_first__closure_iface,
	"flow_slice_first__field_closure": flow_slice_first__field_closure,
	"flow_slice_first__closure_field": flow_slice_first__closure_field,
	"flow_slice_first__field_iface": flow_slice_first__field_iface,
	"flow_slice_first__iface_field": flow_slice_first__iface_field,
	"flow_slice_first__ref_closure": flow_slice_first__ref_closure,
	"flow_slice_first__closure_ref": flow_slice_first__closure_ref,
	"flow_slice_first__ref_iface": flow_slice_first__ref_iface,
	"flow_slice_first__iface_ref": flow_slice_first__iface_ref,
	"flow_slice_first__closure_closure": flow_slice_first__closure_closure,
	"flow_slice_first__iface_iface": flow_slice_first__iface_iface,
	"flow_slice_first__generic_generic": flow_slice_first__generic_generic,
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
	"flow_slice_first_string__call_generic": flow_slice_first_string__call_generic,
	"flow_slice_first_string__call_iface": flow_slice_first_string__call_iface,
	"flow_slice_first_string__call_closure": flow_slice_first_string__call_closure,
	"flow_slice_first_string__generic_call": flow_slice_first_string__generic_call,
	"flow_slice_first_string__generic_iface": flow_slice_first_string__generic_iface,
	"flow_slice_first_string__generic_closure": flow_slice_first_string__generic_closure,
	"flow_slice_first_string__iface_call": flow_slice_first_string__iface_call,
	"flow_slice_first_string__iface_generic": flow_slice_first_string__iface_generic,
	"flow_slice_first_string__iface_closure": flow_slice_first_string__iface_closure,
	"flow_slice_first_string__closure_call": flow_slice_first_string__closure_call,
	"flow_slice_first_string__closure_generic": flow_slice_first_string__closure_generic,
	"flow_slice_first_string__closure_iface": flow_slice_first_string__closure_iface,
	"flow_slice_first_string__field_closure": flow_slice_first_string__field_closure,
	"flow_slice_first_string__closure_field": flow_slice_first_string__closure_field,
	"flow_slice_first_string__field_iface": flow_slice_first_string__field_iface,
	"flow_slice_first_string__iface_field": flow_slice_first_string__iface_field,
	"flow_slice_first_string__ref_closure": flow_slice_first_string__ref_closure,
	"flow_slice_first_string__closure_ref": flow_slice_first_string__closure_ref,
	"flow_slice_first_string__ref_iface": flow_slice_first_string__ref_iface,
	"flow_slice_first_string__iface_ref": flow_slice_first_string__iface_ref,
	"flow_slice_first_string__closure_closure": flow_slice_first_string__closure_closure,
	"flow_slice_first_string__iface_iface": flow_slice_first_string__iface_iface,
	"flow_slice_first_string__generic_generic": flow_slice_first_string__generic_generic,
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
