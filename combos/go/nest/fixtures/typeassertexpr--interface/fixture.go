package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__call_generic interface{ get() int }

type flowG_flow_assert_interface__call_generic struct{ n int }

func (g flowG_flow_assert_interface__call_generic) get() int {rt.P("fixture.go:17:52 flowG_flow_assert_interface__call_generic.get")
	return g.n
}

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:21:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__call_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__call_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:35:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_assert_interface__call_generic() {rt.P("fixture.go:40:6 flow_assert_interface__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type flowGetter_flow_assert_interface__call_iface interface{ get() int }

type flowG_flow_assert_interface__call_iface struct{ n int }

func (g flowG_flow_assert_interface__call_iface) get() int {rt.P("fixture.go:49:50 flowG_flow_assert_interface__call_iface.get")
	return g.n
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:57:28 ctxImplECallIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__call_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__call_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:70:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_assert_interface__call_iface() {rt.P("fixture.go:76:6 flow_assert_interface__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

type flowGetter_flow_assert_interface__call_closure interface{ get() int }

type flowG_flow_assert_interface__call_closure struct{ n int }

func (g flowG_flow_assert_interface__call_closure) get() int {rt.P("fixture.go:85:52 flowG_flow_assert_interface__call_closure.get")
	return g.n
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:89:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:91:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__call_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__call_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

func flow_assert_interface__call_closure() {rt.P("fixture.go:106:6 flow_assert_interface__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

type flowGetter_flow_assert_interface__generic_call interface{ get() int }

type flowG_flow_assert_interface__generic_call struct{ n int }

func (g flowG_flow_assert_interface__generic_call) get() int {rt.P("fixture.go:115:52 flowG_flow_assert_interface__generic_call.get")
	return g.n
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:119:6 ctxCallEGenericCallIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__generic_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__generic_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__generic_call() {rt.P("fixture.go:132:6 flow_assert_interface__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:137:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type flowGetter_flow_assert_interface__generic_iface interface{ get() int }

type flowG_flow_assert_interface__generic_iface struct{ n int }

func (g flowG_flow_assert_interface__generic_iface) get() int {rt.P("fixture.go:147:53 flowG_flow_assert_interface__generic_iface.get")
	return g.n
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:155:31 ctxImplEGenericIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__generic_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__generic_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__generic_iface() {rt.P("fixture.go:168:6 flow_assert_interface__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:173:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_flow_assert_interface__generic_closure interface{ get() int }

type flowG_flow_assert_interface__generic_closure struct{ n int }

func (g flowG_flow_assert_interface__generic_closure) get() int {rt.P("fixture.go:184:55 flowG_flow_assert_interface__generic_closure.get")
	return g.n
}

func flow_assert_interface__generic_closure() {rt.P("fixture.go:188:6 flow_assert_interface__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:193:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:196:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__generic_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__generic_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

type flowGetter_flow_assert_interface__iface_call interface{ get() int }

type flowG_flow_assert_interface__iface_call struct{ n int }

func (g flowG_flow_assert_interface__iface_call) get() int {rt.P("fixture.go:215:50 flowG_flow_assert_interface__iface_call.get")
	return g.n
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:219:6 ctxCallEIfaceCallIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:236:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_assert_interface__iface_call() {rt.P("fixture.go:241:6 flow_assert_interface__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__iface_generic interface{ get() int }

type flowG_flow_assert_interface__iface_generic struct{ n int }

func (g flowG_flow_assert_interface__iface_generic) get() int {rt.P("fixture.go:251:53 flowG_flow_assert_interface__iface_generic.get")
	return g.n
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:255:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:273:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_assert_interface__iface_generic() {rt.P("fixture.go:278:6 flow_assert_interface__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__iface_closure interface{ get() int }

type flowG_flow_assert_interface__iface_closure struct{ n int }

func (g flowG_flow_assert_interface__iface_closure) get() int {rt.P("fixture.go:288:53 flowG_flow_assert_interface__iface_closure.get")
	return g.n
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:296:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:298:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__iface_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__iface_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

func flow_assert_interface__iface_closure() {rt.P("fixture.go:313:6 flow_assert_interface__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__closure_call interface{ get() int }

type flowG_flow_assert_interface__closure_call struct{ n int }

func (g flowG_flow_assert_interface__closure_call) get() int {rt.P("fixture.go:323:52 flowG_flow_assert_interface__closure_call.get")
	return g.n
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:327:6 ctxCallEClosureCallIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__closure_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__closure_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__closure_call() {rt.P("fixture.go:340:6 flow_assert_interface__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:342:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface__closure_generic interface{ get() int }

type flowG_flow_assert_interface__closure_generic struct{ n int }

func (g flowG_flow_assert_interface__closure_generic) get() int {rt.P("fixture.go:353:55 flowG_flow_assert_interface__closure_generic.get")
	return g.n
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:357:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__closure_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__closure_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__closure_generic() {rt.P("fixture.go:371:6 flow_assert_interface__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:373:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface__closure_iface interface{ get() int }

type flowG_flow_assert_interface__closure_iface struct{ n int }

func (g flowG_flow_assert_interface__closure_iface) get() int {rt.P("fixture.go:384:53 flowG_flow_assert_interface__closure_iface.get")
	return g.n
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:392:31 ctxImplEClosureIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__closure_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__closure_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__closure_iface() {rt.P("fixture.go:405:6 flow_assert_interface__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:407:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface__field_closure interface{ get() int }

type flowG_flow_assert_interface__field_closure struct{ n int }

func (g flowG_flow_assert_interface__field_closure) get() int {rt.P("fixture.go:419:53 flowG_flow_assert_interface__field_closure.get")
	return g.n
}

type ctxBoxEFieldClosure struct{ f int }

func flow_assert_interface__field_closure() {rt.P("fixture.go:425:6 flow_assert_interface__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:431:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__field_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__field_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

type flowGetter_flow_assert_interface__closure_field interface{ get() int }

type flowG_flow_assert_interface__closure_field struct{ n int }

func (g flowG_flow_assert_interface__closure_field) get() int {rt.P("fixture.go:450:53 flowG_flow_assert_interface__closure_field.get")
	return g.n
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_assert_interface__closure_field() {rt.P("fixture.go:456:6 flow_assert_interface__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:458:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__closure_field{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__closure_field)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface__field_iface interface{ get() int }

type flowG_flow_assert_interface__field_iface struct{ n int }

func (g flowG_flow_assert_interface__field_iface) get() int {rt.P("fixture.go:481:51 flowG_flow_assert_interface__field_iface.get")
	return g.n
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:489:29 ctxImplEFieldIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__field_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__field_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxBoxEFieldIface struct{ f int }

func flow_assert_interface__field_iface() {rt.P("fixture.go:504:6 flow_assert_interface__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_flow_assert_interface__iface_field interface{ get() int }

type flowG_flow_assert_interface__iface_field struct{ n int }

func (g flowG_flow_assert_interface__iface_field) get() int {rt.P("fixture.go:518:51 flowG_flow_assert_interface__iface_field.get")
	return g.n
}

type ctxBoxEIfaceFieldIn struct{ f int }

type ctxRunnerEIfaceField interface{ Run(src int) }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:528:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_field{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_field)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__iface_field() {rt.P("fixture.go:545:6 flow_assert_interface__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__ref_closure interface{ get() int }

type flowG_flow_assert_interface__ref_closure struct{ n int }

func (g flowG_flow_assert_interface__ref_closure) get() int {rt.P("fixture.go:555:51 flowG_flow_assert_interface__ref_closure.get")
	return g.n
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:559:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_assert_interface__ref_closure() {rt.P("fixture.go:563:6 flow_assert_interface__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:569:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__ref_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__ref_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

type flowGetter_flow_assert_interface__closure_ref interface{ get() int }

type flowG_flow_assert_interface__closure_ref struct{ n int }

func (g flowG_flow_assert_interface__closure_ref) get() int {rt.P("fixture.go:588:51 flowG_flow_assert_interface__closure_ref.get")
	return g.n
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:592:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_assert_interface__closure_ref() {rt.P("fixture.go:596:6 flow_assert_interface__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:598:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__closure_ref{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__closure_ref)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface__ref_iface interface{ get() int }

type flowG_flow_assert_interface__ref_iface struct{ n int }

func (g flowG_flow_assert_interface__ref_iface) get() int {rt.P("fixture.go:621:49 flowG_flow_assert_interface__ref_iface.get")
	return g.n
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:629:27 ctxImplERefIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__ref_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__ref_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:642:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_assert_interface__ref_iface() {rt.P("fixture.go:646:6 flow_assert_interface__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_flow_assert_interface__iface_ref interface{ get() int }

type flowG_flow_assert_interface__iface_ref struct{ n int }

func (g flowG_flow_assert_interface__iface_ref) get() int {rt.P("fixture.go:660:49 flowG_flow_assert_interface__iface_ref.get")
	return g.n
}

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:664:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:672:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_ref{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_ref)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__iface_ref() {rt.P("fixture.go:689:6 flow_assert_interface__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__closure_closure interface{ get() int }

type flowG_flow_assert_interface__closure_closure struct{ n int }

func (g flowG_flow_assert_interface__closure_closure) get() int {rt.P("fixture.go:699:55 flowG_flow_assert_interface__closure_closure.get")
	return g.n
}

func flow_assert_interface__closure_closure() {rt.P("fixture.go:703:6 flow_assert_interface__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:705:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:707:14 func-lit")
			x := ctxSrc
			u := 20
			_ = u
			var i any = flowG_flow_assert_interface__closure_closure{n: x}
			s, ok := i.(flowGetter_flow_assert_interface__closure_closure)
			r := -5
			if ok {
				r = s.get()
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowGetter_flow_assert_interface__iface_iface interface{ get() int }

type flowG_flow_assert_interface__iface_iface struct{ n int }

func (g flowG_flow_assert_interface__iface_iface) get() int {rt.P("fixture.go:728:51 flowG_flow_assert_interface__iface_iface.get")
	return g.n
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:736:29 ctxImplEIfaceIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:753:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_assert_interface__iface_iface() {rt.P("fixture.go:759:6 flow_assert_interface__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__generic_generic interface{ get() int }

type flowG_flow_assert_interface__generic_generic struct{ n int }

func (g flowG_flow_assert_interface__generic_generic) get() int {rt.P("fixture.go:769:55 flowG_flow_assert_interface__generic_generic.get")
	return g.n
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:773:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__generic_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__generic_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__generic_generic() {rt.P("fixture.go:787:6 flow_assert_interface__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:792:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

type flowGetter_ctrl_1__call_generic interface{ get() int }

type flowG_ctrl_1__call_generic struct{ n int }

func (g flowG_ctrl_1__call_generic) get() int {rt.P("fixture.go:802:37 flowG_ctrl_1__call_generic.get")
	return g.n
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:806:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__call_generic{n: x}
	s, ok := i.(flowGetter_ctrl_1__call_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:820:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:825:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

type flowGetter_ctrl_1__call_iface interface{ get() int }

type flowG_ctrl_1__call_iface struct{ n int }

func (g flowG_ctrl_1__call_iface) get() int {rt.P("fixture.go:834:35 flowG_ctrl_1__call_iface.get")
	return g.n
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:842:28 ctxImplCCallIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__call_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__call_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxCallCCallIface(ctxArg int) {rt.P("fixture.go:855:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__call_iface() {rt.P("fixture.go:861:6 ctrl_1__call_iface")
	ctxS := source()
	ctxCallCCallIface(ctxS)
}

type flowGetter_ctrl_1__call_closure interface{ get() int }

type flowG_ctrl_1__call_closure struct{ n int }

func (g flowG_ctrl_1__call_closure) get() int {rt.P("fixture.go:870:37 flowG_ctrl_1__call_closure.get")
	return g.n
}

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:874:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:876:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__call_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__call_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:891:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

type flowGetter_ctrl_1__generic_call interface{ get() int }

type flowG_ctrl_1__generic_call struct{ n int }

func (g flowG_ctrl_1__generic_call) get() int {rt.P("fixture.go:900:37 flowG_ctrl_1__generic_call.get")
	return g.n
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:904:6 ctxCallCGenericCallIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__generic_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__generic_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__generic_call() {rt.P("fixture.go:917:6 ctrl_1__generic_call")
	ctxS := source()
	ctxGenCGenericCall(ctxS)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:922:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallCGenericCallIn(ctxSIn)
}

type flowGetter_ctrl_1__generic_iface interface{ get() int }

type flowG_ctrl_1__generic_iface struct{ n int }

func (g flowG_ctrl_1__generic_iface) get() int {rt.P("fixture.go:932:38 flowG_ctrl_1__generic_iface.get")
	return g.n
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:940:31 ctxImplCGenericIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__generic_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__generic_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__generic_iface() {rt.P("fixture.go:953:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxGenCGenericIface(ctxS)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:958:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_ctrl_1__generic_closure interface{ get() int }

type flowG_ctrl_1__generic_closure struct{ n int }

func (g flowG_ctrl_1__generic_closure) get() int {rt.P("fixture.go:969:40 flowG_ctrl_1__generic_closure.get")
	return g.n
}

func ctrl_1__generic_closure() {rt.P("fixture.go:973:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:978:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:981:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__generic_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__generic_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

type flowGetter_ctrl_1__iface_call interface{ get() int }

type flowG_ctrl_1__iface_call struct{ n int }

func (g flowG_ctrl_1__iface_call) get() int {rt.P("fixture.go:1000:35 flowG_ctrl_1__iface_call.get")
	return g.n
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:1004:6 ctxCallCIfaceCallIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxRunnerCIfaceCall interface{ Run(src int) }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) {rt.P("fixture.go:1021:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallCIfaceCallIn(ctxSIn)
}

func ctrl_1__iface_call() {rt.P("fixture.go:1026:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__iface_generic interface{ get() int }

type flowG_ctrl_1__iface_generic struct{ n int }

func (g flowG_ctrl_1__iface_generic) get() int {rt.P("fixture.go:1036:38 flowG_ctrl_1__iface_generic.get")
	return g.n
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1040:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_generic{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:1058:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenCIfaceGenericIn(ctxSIn)
}

func ctrl_1__iface_generic() {rt.P("fixture.go:1063:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__iface_closure interface{ get() int }

type flowG_ctrl_1__iface_closure struct{ n int }

func (g flowG_ctrl_1__iface_closure) get() int {rt.P("fixture.go:1073:38 flowG_ctrl_1__iface_closure.get")
	return g.n
}

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:1081:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1083:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__iface_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__iface_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:1098:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__closure_call interface{ get() int }

type flowG_ctrl_1__closure_call struct{ n int }

func (g flowG_ctrl_1__closure_call) get() int {rt.P("fixture.go:1108:37 flowG_ctrl_1__closure_call.get")
	return g.n
}

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:1112:6 ctxCallCClosureCallIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__closure_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__closure_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__closure_call() {rt.P("fixture.go:1125:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1127:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_ctrl_1__closure_generic interface{ get() int }

type flowG_ctrl_1__closure_generic struct{ n int }

func (g flowG_ctrl_1__closure_generic) get() int {rt.P("fixture.go:1138:40 flowG_ctrl_1__closure_generic.get")
	return g.n
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1142:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__closure_generic{n: x}
	s, ok := i.(flowGetter_ctrl_1__closure_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:1156:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1158:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_ctrl_1__closure_iface interface{ get() int }

type flowG_ctrl_1__closure_iface struct{ n int }

func (g flowG_ctrl_1__closure_iface) get() int {rt.P("fixture.go:1169:38 flowG_ctrl_1__closure_iface.get")
	return g.n
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1177:31 ctxImplCClosureIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__closure_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__closure_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__closure_iface() {rt.P("fixture.go:1190:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1192:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowGetter_ctrl_1__field_closure interface{ get() int }

type flowG_ctrl_1__field_closure struct{ n int }

func (g flowG_ctrl_1__field_closure) get() int {rt.P("fixture.go:1204:38 flowG_ctrl_1__field_closure.get")
	return g.n
}

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:1210:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1216:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__field_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__field_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

type flowGetter_ctrl_1__closure_field interface{ get() int }

type flowG_ctrl_1__closure_field struct{ n int }

func (g flowG_ctrl_1__closure_field) get() int {rt.P("fixture.go:1235:38 flowG_ctrl_1__closure_field.get")
	return g.n
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:1241:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1243:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__closure_field{n: x}
		s, ok := i.(flowGetter_ctrl_1__closure_field)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxCl()
}

type flowGetter_ctrl_1__field_iface interface{ get() int }

type flowG_ctrl_1__field_iface struct{ n int }

func (g flowG_ctrl_1__field_iface) get() int {rt.P("fixture.go:1266:36 flowG_ctrl_1__field_iface.get")
	return g.n
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1274:29 ctxImplCFieldIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__field_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__field_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxBoxCFieldIface struct{ f int }

func ctrl_1__field_iface() {rt.P("fixture.go:1289:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_ctrl_1__iface_field interface{ get() int }

type flowG_ctrl_1__iface_field struct{ n int }

func (g flowG_ctrl_1__iface_field) get() int {rt.P("fixture.go:1303:36 flowG_ctrl_1__iface_field.get")
	return g.n
}

type ctxBoxCIfaceFieldIn struct{ f int }

type ctxRunnerCIfaceField interface{ Run(src int) }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:1313:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_field{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_field)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__iface_field() {rt.P("fixture.go:1330:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__ref_closure interface{ get() int }

type flowG_ctrl_1__ref_closure struct{ n int }

func (g flowG_ctrl_1__ref_closure) get() int {rt.P("fixture.go:1340:36 flowG_ctrl_1__ref_closure.get")
	return g.n
}

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:1344:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1348:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1354:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__ref_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__ref_closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxClIn()
}

type flowGetter_ctrl_1__closure_ref interface{ get() int }

type flowG_ctrl_1__closure_ref struct{ n int }

func (g flowG_ctrl_1__closure_ref) get() int {rt.P("fixture.go:1373:36 flowG_ctrl_1__closure_ref.get")
	return g.n
}

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1377:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1381:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1383:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__closure_ref{n: x}
		s, ok := i.(flowGetter_ctrl_1__closure_ref)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxCl()
}

type flowGetter_ctrl_1__ref_iface interface{ get() int }

type flowG_ctrl_1__ref_iface struct{ n int }

func (g flowG_ctrl_1__ref_iface) get() int {rt.P("fixture.go:1406:34 flowG_ctrl_1__ref_iface.get")
	return g.n
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1414:27 ctxImplCRefIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__ref_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__ref_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxStoreCRefIface(ctxP *int, ctxV int) {rt.P("fixture.go:1427:6 ctxStoreCRefIface")
	*ctxP = ctxV
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1431:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_ctrl_1__iface_ref interface{ get() int }

type flowG_ctrl_1__iface_ref struct{ n int }

func (g flowG_ctrl_1__iface_ref) get() int {rt.P("fixture.go:1445:34 flowG_ctrl_1__iface_ref.get")
	return g.n
}

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1449:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:1457:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_ref{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_ref)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1474:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__closure_closure interface{ get() int }

type flowG_ctrl_1__closure_closure struct{ n int }

func (g flowG_ctrl_1__closure_closure) get() int {rt.P("fixture.go:1484:40 flowG_ctrl_1__closure_closure.get")
	return g.n
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1488:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1490:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1492:14 func-lit")
			x := 10
			u := ctxSrc
			_ = u
			var i any = flowG_ctrl_1__closure_closure{n: x}
			s, ok := i.(flowGetter_ctrl_1__closure_closure)
			r := -5
			if ok {
				r = s.get()
			}
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowGetter_ctrl_1__iface_iface interface{ get() int }

type flowG_ctrl_1__iface_iface struct{ n int }

func (g flowG_ctrl_1__iface_iface) get() int {rt.P("fixture.go:1513:36 flowG_ctrl_1__iface_iface.get")
	return g.n
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1521:29 ctxImplCIfaceIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type ctxRunnerCIfaceIface interface{ Run(src int) }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) {rt.P("fixture.go:1538:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1544:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__generic_generic interface{ get() int }

type flowG_ctrl_1__generic_generic struct{ n int }

func (g flowG_ctrl_1__generic_generic) get() int {rt.P("fixture.go:1554:40 flowG_ctrl_1__generic_generic.get")
	return g.n
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1558:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__generic_generic{n: x}
	s, ok := i.(flowGetter_ctrl_1__generic_generic)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1572:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxGenCGenericGeneric(ctxS)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:1577:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenCGenericGenericIn(ctxSIn)
}

type flowGetter_flow_assert_interface_string__call_generic interface{ get() string }

type flowG_flow_assert_interface_string__call_generic struct{ n string }

func (g flowG_flow_assert_interface_string__call_generic) get() string {rt.P("fixture.go:1587:59 flowG_flow_assert_interface_string__call_generic.get")
	return g.n
}

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1591:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__call_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__call_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1605:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_assert_interface_string__call_generic() {rt.P("fixture.go:1610:6 flow_assert_interface_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type flowGetter_flow_assert_interface_string__call_iface interface{ get() string }

type flowG_flow_assert_interface_string__call_iface struct{ n string }

func (g flowG_flow_assert_interface_string__call_iface) get() string {rt.P("fixture.go:1619:57 flowG_flow_assert_interface_string__call_iface.get")
	return g.n
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1627:29 ctxImplSECallIfaceIn.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__call_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__call_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1640:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_assert_interface_string__call_iface() {rt.P("fixture.go:1646:6 flow_assert_interface_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

type flowGetter_flow_assert_interface_string__call_closure interface{ get() string }

type flowG_flow_assert_interface_string__call_closure struct{ n string }

func (g flowG_flow_assert_interface_string__call_closure) get() string {rt.P("fixture.go:1655:59 flowG_flow_assert_interface_string__call_closure.get")
	return g.n
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1659:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1661:13 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__call_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__call_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_assert_interface_string__call_closure() {rt.P("fixture.go:1676:6 flow_assert_interface_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

type flowGetter_flow_assert_interface_string__generic_call interface{ get() string }

type flowG_flow_assert_interface_string__generic_call struct{ n string }

func (g flowG_flow_assert_interface_string__generic_call) get() string {rt.P("fixture.go:1685:59 flowG_flow_assert_interface_string__generic_call.get")
	return g.n
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1689:6 ctxCallSEGenericCallIn")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__generic_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__generic_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__generic_call() {rt.P("fixture.go:1702:6 flow_assert_interface_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1707:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type flowGetter_flow_assert_interface_string__generic_iface interface{ get() string }

type flowG_flow_assert_interface_string__generic_iface struct{ n string }

func (g flowG_flow_assert_interface_string__generic_iface) get() string {rt.P("fixture.go:1717:60 flowG_flow_assert_interface_string__generic_iface.get")
	return g.n
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1725:32 ctxImplSEGenericIfaceIn.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__generic_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__generic_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__generic_iface() {rt.P("fixture.go:1738:6 flow_assert_interface_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1743:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_flow_assert_interface_string__generic_closure interface{ get() string }

type flowG_flow_assert_interface_string__generic_closure struct{ n string }

func (g flowG_flow_assert_interface_string__generic_closure) get() string {rt.P("fixture.go:1754:62 flowG_flow_assert_interface_string__generic_closure.get")
	return g.n
}

func flow_assert_interface_string__generic_closure() {rt.P("fixture.go:1758:6 flow_assert_interface_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1763:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1766:13 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__generic_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__generic_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowGetter_flow_assert_interface_string__iface_call interface{ get() string }

type flowG_flow_assert_interface_string__iface_call struct{ n string }

func (g flowG_flow_assert_interface_string__iface_call) get() string {rt.P("fixture.go:1785:57 flowG_flow_assert_interface_string__iface_call.get")
	return g.n
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1789:6 ctxCallSEIfaceCallIn")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__iface_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__iface_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1806:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_assert_interface_string__iface_call() {rt.P("fixture.go:1811:6 flow_assert_interface_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface_string__iface_generic interface{ get() string }

type flowG_flow_assert_interface_string__iface_generic struct{ n string }

func (g flowG_flow_assert_interface_string__iface_generic) get() string {rt.P("fixture.go:1821:60 flowG_flow_assert_interface_string__iface_generic.get")
	return g.n
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1825:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__iface_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__iface_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1843:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_assert_interface_string__iface_generic() {rt.P("fixture.go:1848:6 flow_assert_interface_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface_string__iface_closure interface{ get() string }

type flowG_flow_assert_interface_string__iface_closure struct{ n string }

func (g flowG_flow_assert_interface_string__iface_closure) get() string {rt.P("fixture.go:1858:60 flowG_flow_assert_interface_string__iface_closure.get")
	return g.n
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1866:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1868:13 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__iface_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__iface_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

func flow_assert_interface_string__iface_closure() {rt.P("fixture.go:1883:6 flow_assert_interface_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface_string__closure_call interface{ get() string }

type flowG_flow_assert_interface_string__closure_call struct{ n string }

func (g flowG_flow_assert_interface_string__closure_call) get() string {rt.P("fixture.go:1893:59 flowG_flow_assert_interface_string__closure_call.get")
	return g.n
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1897:6 ctxCallSEClosureCallIn")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__closure_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__closure_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__closure_call() {rt.P("fixture.go:1910:6 flow_assert_interface_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1912:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface_string__closure_generic interface{ get() string }

type flowG_flow_assert_interface_string__closure_generic struct{ n string }

func (g flowG_flow_assert_interface_string__closure_generic) get() string {rt.P("fixture.go:1923:62 flowG_flow_assert_interface_string__closure_generic.get")
	return g.n
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1927:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__closure_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__closure_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__closure_generic() {rt.P("fixture.go:1941:6 flow_assert_interface_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1943:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface_string__closure_iface interface{ get() string }

type flowG_flow_assert_interface_string__closure_iface struct{ n string }

func (g flowG_flow_assert_interface_string__closure_iface) get() string {rt.P("fixture.go:1954:60 flowG_flow_assert_interface_string__closure_iface.get")
	return g.n
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1962:32 ctxImplSEClosureIfaceIn.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__closure_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__closure_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__closure_iface() {rt.P("fixture.go:1975:6 flow_assert_interface_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1977:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface_string__field_closure interface{ get() string }

type flowG_flow_assert_interface_string__field_closure struct{ n string }

func (g flowG_flow_assert_interface_string__field_closure) get() string {rt.P("fixture.go:1989:60 flowG_flow_assert_interface_string__field_closure.get")
	return g.n
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_assert_interface_string__field_closure() {rt.P("fixture.go:1995:6 flow_assert_interface_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2001:13 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__field_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__field_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowGetter_flow_assert_interface_string__closure_field interface{ get() string }

type flowG_flow_assert_interface_string__closure_field struct{ n string }

func (g flowG_flow_assert_interface_string__closure_field) get() string {rt.P("fixture.go:2020:60 flowG_flow_assert_interface_string__closure_field.get")
	return g.n
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_assert_interface_string__closure_field() {rt.P("fixture.go:2026:6 flow_assert_interface_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2028:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__closure_field{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__closure_field)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface_string__field_iface interface{ get() string }

type flowG_flow_assert_interface_string__field_iface struct{ n string }

func (g flowG_flow_assert_interface_string__field_iface) get() string {rt.P("fixture.go:2051:58 flowG_flow_assert_interface_string__field_iface.get")
	return g.n
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2059:30 ctxImplSEFieldIfaceIn.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__field_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__field_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_assert_interface_string__field_iface() {rt.P("fixture.go:2074:6 flow_assert_interface_string__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEFieldIfaceIn = ctxImplSEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_flow_assert_interface_string__iface_field interface{ get() string }

type flowG_flow_assert_interface_string__iface_field struct{ n string }

func (g flowG_flow_assert_interface_string__iface_field) get() string {rt.P("fixture.go:2088:58 flowG_flow_assert_interface_string__iface_field.get")
	return g.n
}

type ctxBoxSEIfaceFieldIn struct{ f string }

type ctxRunnerSEIfaceField interface{ Run(src string) }

type ctxImplSEIfaceField struct{}

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:2098:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__iface_field{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__iface_field)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__iface_field() {rt.P("fixture.go:2115:6 flow_assert_interface_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface_string__ref_closure interface{ get() string }

type flowG_flow_assert_interface_string__ref_closure struct{ n string }

func (g flowG_flow_assert_interface_string__ref_closure) get() string {rt.P("fixture.go:2125:58 flowG_flow_assert_interface_string__ref_closure.get")
	return g.n
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2129:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_assert_interface_string__ref_closure() {rt.P("fixture.go:2133:6 flow_assert_interface_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2139:13 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__ref_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__ref_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowGetter_flow_assert_interface_string__closure_ref interface{ get() string }

type flowG_flow_assert_interface_string__closure_ref struct{ n string }

func (g flowG_flow_assert_interface_string__closure_ref) get() string {rt.P("fixture.go:2158:58 flowG_flow_assert_interface_string__closure_ref.get")
	return g.n
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2162:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_assert_interface_string__closure_ref() {rt.P("fixture.go:2166:6 flow_assert_interface_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2168:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__closure_ref{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__closure_ref)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface_string__ref_iface interface{ get() string }

type flowG_flow_assert_interface_string__ref_iface struct{ n string }

func (g flowG_flow_assert_interface_string__ref_iface) get() string {rt.P("fixture.go:2191:56 flowG_flow_assert_interface_string__ref_iface.get")
	return g.n
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2199:28 ctxImplSERefIfaceIn.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__ref_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__ref_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:2212:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_assert_interface_string__ref_iface() {rt.P("fixture.go:2216:6 flow_assert_interface_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_flow_assert_interface_string__iface_ref interface{ get() string }

type flowG_flow_assert_interface_string__iface_ref struct{ n string }

func (g flowG_flow_assert_interface_string__iface_ref) get() string {rt.P("fixture.go:2230:56 flowG_flow_assert_interface_string__iface_ref.get")
	return g.n
}

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2234:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:2242:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__iface_ref{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__iface_ref)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__iface_ref() {rt.P("fixture.go:2259:6 flow_assert_interface_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface_string__closure_closure interface{ get() string }

type flowG_flow_assert_interface_string__closure_closure struct{ n string }

func (g flowG_flow_assert_interface_string__closure_closure) get() string {rt.P("fixture.go:2269:62 flowG_flow_assert_interface_string__closure_closure.get")
	return g.n
}

func flow_assert_interface_string__closure_closure() {rt.P("fixture.go:2273:6 flow_assert_interface_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2275:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2277:14 func-lit")
			x := ctxSrc
			u := "c20"
			_ = u
			var i any = flowG_flow_assert_interface_string__closure_closure{n: x}
			s, ok := i.(flowGetter_flow_assert_interface_string__closure_closure)
			r := "mark"
			if ok {
				r = s.get()
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowGetter_flow_assert_interface_string__iface_iface interface{ get() string }

type flowG_flow_assert_interface_string__iface_iface struct{ n string }

func (g flowG_flow_assert_interface_string__iface_iface) get() string {rt.P("fixture.go:2298:58 flowG_flow_assert_interface_string__iface_iface.get")
	return g.n
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2306:30 ctxImplSEIfaceIfaceIn.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__iface_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__iface_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2323:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_assert_interface_string__iface_iface() {rt.P("fixture.go:2329:6 flow_assert_interface_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface_string__generic_generic interface{ get() string }

type flowG_flow_assert_interface_string__generic_generic struct{ n string }

func (g flowG_flow_assert_interface_string__generic_generic) get() string {rt.P("fixture.go:2339:62 flowG_flow_assert_interface_string__generic_generic.get")
	return g.n
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2343:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__generic_generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__generic_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__generic_generic() {rt.P("fixture.go:2357:6 flow_assert_interface_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2362:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

type flowGetter_ctrl_2__call_generic interface{ get() string }

type flowG_ctrl_2__call_generic struct{ n string }

func (g flowG_ctrl_2__call_generic) get() string {rt.P("fixture.go:2372:37 flowG_ctrl_2__call_generic.get")
	return g.n
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2376:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__call_generic{n: x}
	s, ok := i.(flowGetter_ctrl_2__call_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:2390:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:2395:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

type flowGetter_ctrl_2__call_iface interface{ get() string }

type flowG_ctrl_2__call_iface struct{ n string }

func (g flowG_ctrl_2__call_iface) get() string {rt.P("fixture.go:2404:35 flowG_ctrl_2__call_iface.get")
	return g.n
}

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2412:29 ctxImplSCCallIfaceIn.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__call_iface{n: x}
	s, ok := i.(flowGetter_ctrl_2__call_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctxCallSCCallIface(ctxArg string) {rt.P("fixture.go:2425:6 ctxCallSCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCCallIfaceIn = ctxImplSCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__call_iface() {rt.P("fixture.go:2431:6 ctrl_2__call_iface")
	ctxS := sourceString()
	ctxCallSCCallIface(ctxS)
}

type flowGetter_ctrl_2__call_closure interface{ get() string }

type flowG_ctrl_2__call_closure struct{ n string }

func (g flowG_ctrl_2__call_closure) get() string {rt.P("fixture.go:2440:37 flowG_ctrl_2__call_closure.get")
	return g.n
}

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:2444:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2446:13 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__call_closure{n: x}
		s, ok := i.(flowGetter_ctrl_2__call_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:2461:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

type flowGetter_ctrl_2__generic_call interface{ get() string }

type flowG_ctrl_2__generic_call struct{ n string }

func (g flowG_ctrl_2__generic_call) get() string {rt.P("fixture.go:2470:37 flowG_ctrl_2__generic_call.get")
	return g.n
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:2474:6 ctxCallSCGenericCallIn")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__generic_call{n: x}
	s, ok := i.(flowGetter_ctrl_2__generic_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__generic_call() {rt.P("fixture.go:2487:6 ctrl_2__generic_call")
	ctxS := sourceString()
	ctxGenSCGenericCall(ctxS)
}

func ctxGenSCGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2492:6 ctxGenSCGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSCGenericCallIn(ctxSIn)
}

type flowGetter_ctrl_2__generic_iface interface{ get() string }

type flowG_ctrl_2__generic_iface struct{ n string }

func (g flowG_ctrl_2__generic_iface) get() string {rt.P("fixture.go:2502:38 flowG_ctrl_2__generic_iface.get")
	return g.n
}

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2510:32 ctxImplSCGenericIfaceIn.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__generic_iface{n: x}
	s, ok := i.(flowGetter_ctrl_2__generic_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__generic_iface() {rt.P("fixture.go:2523:6 ctrl_2__generic_iface")
	ctxS := sourceString()
	ctxGenSCGenericIface(ctxS)
}

func ctxGenSCGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2528:6 ctxGenSCGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCGenericIfaceIn = ctxImplSCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_ctrl_2__generic_closure interface{ get() string }

type flowG_ctrl_2__generic_closure struct{ n string }

func (g flowG_ctrl_2__generic_closure) get() string {rt.P("fixture.go:2539:40 flowG_ctrl_2__generic_closure.get")
	return g.n
}

func ctrl_2__generic_closure() {rt.P("fixture.go:2543:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2548:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2551:13 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__generic_closure{n: x}
		s, ok := i.(flowGetter_ctrl_2__generic_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowGetter_ctrl_2__iface_call interface{ get() string }

type flowG_ctrl_2__iface_call struct{ n string }

func (g flowG_ctrl_2__iface_call) get() string {rt.P("fixture.go:2570:35 flowG_ctrl_2__iface_call.get")
	return g.n
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:2574:6 ctxCallSCIfaceCallIn")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__iface_call{n: x}
	s, ok := i.(flowGetter_ctrl_2__iface_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxRunnerSCIfaceCall interface{ Run(src string) }

type ctxImplSCIfaceCall struct{}

func (ctxImplSCIfaceCall) Run(ctxArg string) {rt.P("fixture.go:2591:27 ctxImplSCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSCIfaceCallIn(ctxSIn)
}

func ctrl_2__iface_call() {rt.P("fixture.go:2596:6 ctrl_2__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceCall = ctxImplSCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_2__iface_generic interface{ get() string }

type flowG_ctrl_2__iface_generic struct{ n string }

func (g flowG_ctrl_2__iface_generic) get() string {rt.P("fixture.go:2606:38 flowG_ctrl_2__iface_generic.get")
	return g.n
}

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2610:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__iface_generic{n: x}
	s, ok := i.(flowGetter_ctrl_2__iface_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxRunnerSCIfaceGeneric interface{ Run(src string) }

type ctxImplSCIfaceGeneric struct{}

func (ctxImplSCIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:2628:30 ctxImplSCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSCIfaceGenericIn(ctxSIn)
}

func ctrl_2__iface_generic() {rt.P("fixture.go:2633:6 ctrl_2__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceGeneric = ctxImplSCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_2__iface_closure interface{ get() string }

type flowG_ctrl_2__iface_closure struct{ n string }

func (g flowG_ctrl_2__iface_closure) get() string {rt.P("fixture.go:2643:38 flowG_ctrl_2__iface_closure.get")
	return g.n
}

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:2651:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2653:13 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__iface_closure{n: x}
		s, ok := i.(flowGetter_ctrl_2__iface_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:2668:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_2__closure_call interface{ get() string }

type flowG_ctrl_2__closure_call struct{ n string }

func (g flowG_ctrl_2__closure_call) get() string {rt.P("fixture.go:2678:37 flowG_ctrl_2__closure_call.get")
	return g.n
}

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:2682:6 ctxCallSCClosureCallIn")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__closure_call{n: x}
	s, ok := i.(flowGetter_ctrl_2__closure_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__closure_call() {rt.P("fixture.go:2695:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2697:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_ctrl_2__closure_generic interface{ get() string }

type flowG_ctrl_2__closure_generic struct{ n string }

func (g flowG_ctrl_2__closure_generic) get() string {rt.P("fixture.go:2708:40 flowG_ctrl_2__closure_generic.get")
	return g.n
}

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2712:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__closure_generic{n: x}
	s, ok := i.(flowGetter_ctrl_2__closure_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:2726:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2728:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowGetter_ctrl_2__closure_iface interface{ get() string }

type flowG_ctrl_2__closure_iface struct{ n string }

func (g flowG_ctrl_2__closure_iface) get() string {rt.P("fixture.go:2739:38 flowG_ctrl_2__closure_iface.get")
	return g.n
}

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2747:32 ctxImplSCClosureIfaceIn.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__closure_iface{n: x}
	s, ok := i.(flowGetter_ctrl_2__closure_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__closure_iface() {rt.P("fixture.go:2760:6 ctrl_2__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2762:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSCClosureIfaceIn = ctxImplSCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowGetter_ctrl_2__field_closure interface{ get() string }

type flowG_ctrl_2__field_closure struct{ n string }

func (g flowG_ctrl_2__field_closure) get() string {rt.P("fixture.go:2774:38 flowG_ctrl_2__field_closure.get")
	return g.n
}

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:2780:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2786:13 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__field_closure{n: x}
		s, ok := i.(flowGetter_ctrl_2__field_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowGetter_ctrl_2__closure_field interface{ get() string }

type flowG_ctrl_2__closure_field struct{ n string }

func (g flowG_ctrl_2__closure_field) get() string {rt.P("fixture.go:2805:38 flowG_ctrl_2__closure_field.get")
	return g.n
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:2811:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2813:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__closure_field{n: x}
		s, ok := i.(flowGetter_ctrl_2__closure_field)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxCl()
}

type flowGetter_ctrl_2__field_iface interface{ get() string }

type flowG_ctrl_2__field_iface struct{ n string }

func (g flowG_ctrl_2__field_iface) get() string {rt.P("fixture.go:2836:36 flowG_ctrl_2__field_iface.get")
	return g.n
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2844:30 ctxImplSCFieldIfaceIn.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__field_iface{n: x}
	s, ok := i.(flowGetter_ctrl_2__field_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxBoxSCFieldIface struct{ f string }

func ctrl_2__field_iface() {rt.P("fixture.go:2859:6 ctrl_2__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCFieldIfaceIn = ctxImplSCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_ctrl_2__iface_field interface{ get() string }

type flowG_ctrl_2__iface_field struct{ n string }

func (g flowG_ctrl_2__iface_field) get() string {rt.P("fixture.go:2873:36 flowG_ctrl_2__iface_field.get")
	return g.n
}

type ctxBoxSCIfaceFieldIn struct{ f string }

type ctxRunnerSCIfaceField interface{ Run(src string) }

type ctxImplSCIfaceField struct{}

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2883:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__iface_field{n: x}
	s, ok := i.(flowGetter_ctrl_2__iface_field)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2900:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_2__ref_closure interface{ get() string }

type flowG_ctrl_2__ref_closure struct{ n string }

func (g flowG_ctrl_2__ref_closure) get() string {rt.P("fixture.go:2910:36 flowG_ctrl_2__ref_closure.get")
	return g.n
}

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2914:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:2918:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2924:13 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__ref_closure{n: x}
		s, ok := i.(flowGetter_ctrl_2__ref_closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxClIn()
}

type flowGetter_ctrl_2__closure_ref interface{ get() string }

type flowG_ctrl_2__closure_ref struct{ n string }

func (g flowG_ctrl_2__closure_ref) get() string {rt.P("fixture.go:2943:36 flowG_ctrl_2__closure_ref.get")
	return g.n
}

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2947:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:2951:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2953:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__closure_ref{n: x}
		s, ok := i.(flowGetter_ctrl_2__closure_ref)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxCl()
}

type flowGetter_ctrl_2__ref_iface interface{ get() string }

type flowG_ctrl_2__ref_iface struct{ n string }

func (g flowG_ctrl_2__ref_iface) get() string {rt.P("fixture.go:2976:34 flowG_ctrl_2__ref_iface.get")
	return g.n
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2984:28 ctxImplSCRefIfaceIn.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__ref_iface{n: x}
	s, ok := i.(flowGetter_ctrl_2__ref_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctxStoreSCRefIface(ctxP *string, ctxV string) {rt.P("fixture.go:2997:6 ctxStoreSCRefIface")
	*ctxP = ctxV
}

func ctrl_2__ref_iface() {rt.P("fixture.go:3001:6 ctrl_2__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCRefIfaceIn = ctxImplSCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowGetter_ctrl_2__iface_ref interface{ get() string }

type flowG_ctrl_2__iface_ref struct{ n string }

func (g flowG_ctrl_2__iface_ref) get() string {rt.P("fixture.go:3015:34 flowG_ctrl_2__iface_ref.get")
	return g.n
}

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:3019:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:3027:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__iface_ref{n: x}
	s, ok := i.(flowGetter_ctrl_2__iface_ref)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:3044:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_2__closure_closure interface{ get() string }

type flowG_ctrl_2__closure_closure struct{ n string }

func (g flowG_ctrl_2__closure_closure) get() string {rt.P("fixture.go:3054:40 flowG_ctrl_2__closure_closure.get")
	return g.n
}

func ctrl_2__closure_closure() {rt.P("fixture.go:3058:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:3060:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:3062:14 func-lit")
			x := "c10"
			u := ctxSrc
			_ = u
			var i any = flowG_ctrl_2__closure_closure{n: x}
			s, ok := i.(flowGetter_ctrl_2__closure_closure)
			r := "mark"
			if ok {
				r = s.get()
			}
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowGetter_ctrl_2__iface_iface interface{ get() string }

type flowG_ctrl_2__iface_iface struct{ n string }

func (g flowG_ctrl_2__iface_iface) get() string {rt.P("fixture.go:3083:36 flowG_ctrl_2__iface_iface.get")
	return g.n
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:3091:30 ctxImplSCIfaceIfaceIn.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__iface_iface{n: x}
	s, ok := i.(flowGetter_ctrl_2__iface_iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type ctxRunnerSCIfaceIface interface{ Run(src string) }

type ctxImplSCIfaceIface struct{}

func (ctxImplSCIfaceIface) Run(ctxArg string) {rt.P("fixture.go:3108:28 ctxImplSCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCIfaceIfaceIn = ctxImplSCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__iface_iface() {rt.P("fixture.go:3114:6 ctrl_2__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceIface = ctxImplSCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_2__generic_generic interface{ get() string }

type flowG_ctrl_2__generic_generic struct{ n string }

func (g flowG_ctrl_2__generic_generic) get() string {rt.P("fixture.go:3124:40 flowG_ctrl_2__generic_generic.get")
	return g.n
}

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:3128:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__generic_generic{n: x}
	s, ok := i.(flowGetter_ctrl_2__generic_generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__generic_generic() {rt.P("fixture.go:3142:6 ctrl_2__generic_generic")
	ctxS := sourceString()
	ctxGenSCGenericGeneric(ctxS)
}

func ctxGenSCGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:3147:6 ctxGenSCGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSCGenericGenericIn(ctxSIn)
}

var flowVariants = map[string]func(){
	"flow_assert_interface__call_generic": flow_assert_interface__call_generic,
	"flow_assert_interface__call_iface": flow_assert_interface__call_iface,
	"flow_assert_interface__call_closure": flow_assert_interface__call_closure,
	"flow_assert_interface__generic_call": flow_assert_interface__generic_call,
	"flow_assert_interface__generic_iface": flow_assert_interface__generic_iface,
	"flow_assert_interface__generic_closure": flow_assert_interface__generic_closure,
	"flow_assert_interface__iface_call": flow_assert_interface__iface_call,
	"flow_assert_interface__iface_generic": flow_assert_interface__iface_generic,
	"flow_assert_interface__iface_closure": flow_assert_interface__iface_closure,
	"flow_assert_interface__closure_call": flow_assert_interface__closure_call,
	"flow_assert_interface__closure_generic": flow_assert_interface__closure_generic,
	"flow_assert_interface__closure_iface": flow_assert_interface__closure_iface,
	"flow_assert_interface__field_closure": flow_assert_interface__field_closure,
	"flow_assert_interface__closure_field": flow_assert_interface__closure_field,
	"flow_assert_interface__field_iface": flow_assert_interface__field_iface,
	"flow_assert_interface__iface_field": flow_assert_interface__iface_field,
	"flow_assert_interface__ref_closure": flow_assert_interface__ref_closure,
	"flow_assert_interface__closure_ref": flow_assert_interface__closure_ref,
	"flow_assert_interface__ref_iface": flow_assert_interface__ref_iface,
	"flow_assert_interface__iface_ref": flow_assert_interface__iface_ref,
	"flow_assert_interface__closure_closure": flow_assert_interface__closure_closure,
	"flow_assert_interface__iface_iface": flow_assert_interface__iface_iface,
	"flow_assert_interface__generic_generic": flow_assert_interface__generic_generic,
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
	"flow_assert_interface_string__call_generic": flow_assert_interface_string__call_generic,
	"flow_assert_interface_string__call_iface": flow_assert_interface_string__call_iface,
	"flow_assert_interface_string__call_closure": flow_assert_interface_string__call_closure,
	"flow_assert_interface_string__generic_call": flow_assert_interface_string__generic_call,
	"flow_assert_interface_string__generic_iface": flow_assert_interface_string__generic_iface,
	"flow_assert_interface_string__generic_closure": flow_assert_interface_string__generic_closure,
	"flow_assert_interface_string__iface_call": flow_assert_interface_string__iface_call,
	"flow_assert_interface_string__iface_generic": flow_assert_interface_string__iface_generic,
	"flow_assert_interface_string__iface_closure": flow_assert_interface_string__iface_closure,
	"flow_assert_interface_string__closure_call": flow_assert_interface_string__closure_call,
	"flow_assert_interface_string__closure_generic": flow_assert_interface_string__closure_generic,
	"flow_assert_interface_string__closure_iface": flow_assert_interface_string__closure_iface,
	"flow_assert_interface_string__field_closure": flow_assert_interface_string__field_closure,
	"flow_assert_interface_string__closure_field": flow_assert_interface_string__closure_field,
	"flow_assert_interface_string__field_iface": flow_assert_interface_string__field_iface,
	"flow_assert_interface_string__iface_field": flow_assert_interface_string__iface_field,
	"flow_assert_interface_string__ref_closure": flow_assert_interface_string__ref_closure,
	"flow_assert_interface_string__closure_ref": flow_assert_interface_string__closure_ref,
	"flow_assert_interface_string__ref_iface": flow_assert_interface_string__ref_iface,
	"flow_assert_interface_string__iface_ref": flow_assert_interface_string__iface_ref,
	"flow_assert_interface_string__closure_closure": flow_assert_interface_string__closure_closure,
	"flow_assert_interface_string__iface_iface": flow_assert_interface_string__iface_iface,
	"flow_assert_interface_string__generic_generic": flow_assert_interface_string__generic_generic,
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
