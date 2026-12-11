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

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:21:6 ctxGenECallGenericIn")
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
	return r
}

func ctxCallECallGeneric(ctxArg int) int {rt.P("fixture.go:35:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenECallGenericIn(ctxSIn)
	return ctxRIn
}

func flow_assert_interface__call_generic() {rt.P("fixture.go:41:6 flow_assert_interface__call_generic")
	ctxS := source()
	ctxR := ctxCallECallGeneric(ctxS)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__call_iface interface{ get() int }

type flowG_flow_assert_interface__call_iface struct{ n int }

func (g flowG_flow_assert_interface__call_iface) get() int {rt.P("fixture.go:51:50 flowG_flow_assert_interface__call_iface.get")
	return g.n
}

type ctxRunnerECallIfaceIn interface{ Run(src int) int }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:59:28 ctxImplECallIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__call_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__call_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctxCallECallIface(ctxArg int) int {rt.P("fixture.go:72:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_assert_interface__call_iface() {rt.P("fixture.go:79:6 flow_assert_interface__call_iface")
	ctxS := source()
	ctxR := ctxCallECallIface(ctxS)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__call_closure interface{ get() int }

type flowG_flow_assert_interface__call_closure struct{ n int }

func (g flowG_flow_assert_interface__call_closure) get() int {rt.P("fixture.go:89:52 flowG_flow_assert_interface__call_closure.get")
	return g.n
}

func ctxCallECallClosure(ctxArg int) int {rt.P("fixture.go:93:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:95:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__call_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__call_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_assert_interface__call_closure() {rt.P("fixture.go:111:6 flow_assert_interface__call_closure")
	ctxS := source()
	ctxR := ctxCallECallClosure(ctxS)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__generic_call interface{ get() int }

type flowG_flow_assert_interface__generic_call struct{ n int }

func (g flowG_flow_assert_interface__generic_call) get() int {rt.P("fixture.go:121:52 flowG_flow_assert_interface__generic_call.get")
	return g.n
}

func ctxCallEGenericCallIn(ctxSrc int) int {rt.P("fixture.go:125:6 ctxCallEGenericCallIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__generic_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__generic_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__generic_call() {rt.P("fixture.go:138:6 flow_assert_interface__generic_call")
	ctxS := source()
	ctxR := ctxGenEGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:144:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallEGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowGetter_flow_assert_interface__generic_iface interface{ get() int }

type flowG_flow_assert_interface__generic_iface struct{ n int }

func (g flowG_flow_assert_interface__generic_iface) get() int {rt.P("fixture.go:155:53 flowG_flow_assert_interface__generic_iface.get")
	return g.n
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) int }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:163:31 ctxImplEGenericIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__generic_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__generic_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__generic_iface() {rt.P("fixture.go:176:6 flow_assert_interface__generic_iface")
	ctxS := source()
	ctxR := ctxGenEGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:182:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowGetter_flow_assert_interface__generic_closure interface{ get() int }

type flowG_flow_assert_interface__generic_closure struct{ n int }

func (g flowG_flow_assert_interface__generic_closure) get() int {rt.P("fixture.go:194:55 flowG_flow_assert_interface__generic_closure.get")
	return g.n
}

func flow_assert_interface__generic_closure() {rt.P("fixture.go:198:6 flow_assert_interface__generic_closure")
	ctxS := source()
	ctxR := ctxGenEGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:204:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:207:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__generic_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__generic_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowGetter_flow_assert_interface__iface_call interface{ get() int }

type flowG_flow_assert_interface__iface_call struct{ n int }

func (g flowG_flow_assert_interface__iface_call) get() int {rt.P("fixture.go:227:50 flowG_flow_assert_interface__iface_call.get")
	return g.n
}

func ctxCallEIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:231:6 ctxCallEIfaceCallIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type ctxRunnerEIfaceCall interface{ Run(src int) int }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:248:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallEIfaceCallIn(ctxSIn)
	return ctxRIn
}

func flow_assert_interface__iface_call() {rt.P("fixture.go:254:6 flow_assert_interface__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__iface_generic interface{ get() int }

type flowG_flow_assert_interface__iface_generic struct{ n int }

func (g flowG_flow_assert_interface__iface_generic) get() int {rt.P("fixture.go:265:53 flowG_flow_assert_interface__iface_generic.get")
	return g.n
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:269:6 ctxGenEIfaceGenericIn")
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
	return r
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) int }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:287:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenEIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func flow_assert_interface__iface_generic() {rt.P("fixture.go:293:6 flow_assert_interface__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__iface_closure interface{ get() int }

type flowG_flow_assert_interface__iface_closure struct{ n int }

func (g flowG_flow_assert_interface__iface_closure) get() int {rt.P("fixture.go:304:53 flowG_flow_assert_interface__iface_closure.get")
	return g.n
}

type ctxRunnerEIfaceClosure interface{ Run(src int) int }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:312:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:314:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__iface_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__iface_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_assert_interface__iface_closure() {rt.P("fixture.go:330:6 flow_assert_interface__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__closure_call interface{ get() int }

type flowG_flow_assert_interface__closure_call struct{ n int }

func (g flowG_flow_assert_interface__closure_call) get() int {rt.P("fixture.go:341:52 flowG_flow_assert_interface__closure_call.get")
	return g.n
}

func ctxCallEClosureCallIn(ctxSrc int) int {rt.P("fixture.go:345:6 ctxCallEClosureCallIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__closure_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__closure_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__closure_call() {rt.P("fixture.go:358:6 flow_assert_interface__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:360:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallEClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_flow_assert_interface__closure_generic interface{ get() int }

type flowG_flow_assert_interface__closure_generic struct{ n int }

func (g flowG_flow_assert_interface__closure_generic) get() int {rt.P("fixture.go:373:55 flowG_flow_assert_interface__closure_generic.get")
	return g.n
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:377:6 ctxGenEClosureGenericIn")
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
	return r
}

func flow_assert_interface__closure_generic() {rt.P("fixture.go:391:6 flow_assert_interface__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:393:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenEClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_flow_assert_interface__closure_iface interface{ get() int }

type flowG_flow_assert_interface__closure_iface struct{ n int }

func (g flowG_flow_assert_interface__closure_iface) get() int {rt.P("fixture.go:406:53 flowG_flow_assert_interface__closure_iface.get")
	return g.n
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) int }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:414:31 ctxImplEClosureIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__closure_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__closure_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__closure_iface() {rt.P("fixture.go:427:6 flow_assert_interface__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:429:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_flow_assert_interface__field_closure interface{ get() int }

type flowG_flow_assert_interface__field_closure struct{ n int }

func (g flowG_flow_assert_interface__field_closure) get() int {rt.P("fixture.go:443:53 flowG_flow_assert_interface__field_closure.get")
	return g.n
}

type ctxBoxEFieldClosure struct{ f int }

func (ctxB *ctxBoxEFieldClosure) Run(ctxArg int) {rt.P("fixture.go:449:34 ctxBoxEFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:451:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__field_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__field_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func flow_assert_interface__field_closure() {rt.P("fixture.go:467:6 flow_assert_interface__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_flow_assert_interface__closure_field interface{ get() int }

type flowG_flow_assert_interface__closure_field struct{ n int }

func (g flowG_flow_assert_interface__closure_field) get() int {rt.P("fixture.go:479:53 flowG_flow_assert_interface__closure_field.get")
	return g.n
}

type ctxBoxEClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxEClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:485:38 ctxBoxEClosureFieldIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__closure_field{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__closure_field)
	r := -5
	if ok {
		r = s.get()
	}
	ctxBIn.f = r
}

func flow_assert_interface__closure_field() {rt.P("fixture.go:498:6 flow_assert_interface__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:500:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_flow_assert_interface__field_iface interface{ get() int }

type flowG_flow_assert_interface__field_iface struct{ n int }

func (g flowG_flow_assert_interface__field_iface) get() int {rt.P("fixture.go:515:51 flowG_flow_assert_interface__field_iface.get")
	return g.n
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) int }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:523:29 ctxImplEFieldIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__field_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__field_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type ctxBoxEFieldIface struct{ f int }

func (ctxB *ctxBoxEFieldIface) Run(ctxArg int) {rt.P("fixture.go:538:32 ctxBoxEFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func flow_assert_interface__field_iface() {rt.P("fixture.go:545:6 flow_assert_interface__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_flow_assert_interface__iface_field interface{ get() int }

type flowG_flow_assert_interface__iface_field struct{ n int }

func (g flowG_flow_assert_interface__iface_field) get() int {rt.P("fixture.go:557:51 flowG_flow_assert_interface__iface_field.get")
	return g.n
}

type ctxBoxEIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxEIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:563:36 ctxBoxEIfaceFieldIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_field{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_field)
	r := -5
	if ok {
		r = s.get()
	}
	ctxBIn.f = r
}

type ctxRunnerEIfaceField interface{ Run(src int) int }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) int {rt.P("fixture.go:580:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func flow_assert_interface__iface_field() {rt.P("fixture.go:588:6 flow_assert_interface__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__ref_closure interface{ get() int }

type flowG_flow_assert_interface__ref_closure struct{ n int }

func (g flowG_flow_assert_interface__ref_closure) get() int {rt.P("fixture.go:599:51 flowG_flow_assert_interface__ref_closure.get")
	return g.n
}

func ctxOutERefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:603:6 ctxOutERefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:605:13 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__ref_closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__ref_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func flow_assert_interface__ref_closure() {rt.P("fixture.go:621:6 flow_assert_interface__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutERefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowGetter_flow_assert_interface__closure_ref interface{ get() int }

type flowG_flow_assert_interface__closure_ref struct{ n int }

func (g flowG_flow_assert_interface__closure_ref) get() int {rt.P("fixture.go:633:51 flowG_flow_assert_interface__closure_ref.get")
	return g.n
}

func ctxOutEClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:637:6 ctxOutEClosureRefIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__closure_ref{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__closure_ref)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxOIn = r
}

func flow_assert_interface__closure_ref() {rt.P("fixture.go:650:6 flow_assert_interface__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:652:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutEClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_flow_assert_interface__ref_iface interface{ get() int }

type flowG_flow_assert_interface__ref_iface struct{ n int }

func (g flowG_flow_assert_interface__ref_iface) get() int {rt.P("fixture.go:667:49 flowG_flow_assert_interface__ref_iface.get")
	return g.n
}

type ctxRunnerERefIfaceIn interface{ Run(src int) int }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:675:27 ctxImplERefIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__ref_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__ref_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctxOutERefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:688:6 ctxOutERefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func flow_assert_interface__ref_iface() {rt.P("fixture.go:695:6 flow_assert_interface__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutERefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowGetter_flow_assert_interface__iface_ref interface{ get() int }

type flowG_flow_assert_interface__iface_ref struct{ n int }

func (g flowG_flow_assert_interface__iface_ref) get() int {rt.P("fixture.go:707:49 flowG_flow_assert_interface__iface_ref.get")
	return g.n
}

func ctxOutEIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:711:6 ctxOutEIfaceRefIn")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_ref{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_ref)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxOIn = r
}

type ctxRunnerEIfaceRef interface{ Run(src int) int }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:728:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutEIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func flow_assert_interface__iface_ref() {rt.P("fixture.go:736:6 flow_assert_interface__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__closure_closure interface{ get() int }

type flowG_flow_assert_interface__closure_closure struct{ n int }

func (g flowG_flow_assert_interface__closure_closure) get() int {rt.P("fixture.go:747:55 flowG_flow_assert_interface__closure_closure.get")
	return g.n
}

func flow_assert_interface__closure_closure() {rt.P("fixture.go:751:6 flow_assert_interface__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:753:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:755:14 func-lit")
			x := ctxSrc
			u := 20
			_ = u
			var i any = flowG_flow_assert_interface__closure_closure{n: x}
			s, ok := i.(flowGetter_flow_assert_interface__closure_closure)
			r := -5
			if ok {
				r = s.get()
			}
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_flow_assert_interface__iface_iface interface{ get() int }

type flowG_flow_assert_interface__iface_iface struct{ n int }

func (g flowG_flow_assert_interface__iface_iface) get() int {rt.P("fixture.go:778:51 flowG_flow_assert_interface__iface_iface.get")
	return g.n
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) int }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:786:29 ctxImplEIfaceIfaceIn.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface_iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type ctxRunnerEIfaceIface interface{ Run(src int) int }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:803:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_assert_interface__iface_iface() {rt.P("fixture.go:810:6 flow_assert_interface__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__generic_generic interface{ get() int }

type flowG_flow_assert_interface__generic_generic struct{ n int }

func (g flowG_flow_assert_interface__generic_generic) get() int {rt.P("fixture.go:821:55 flowG_flow_assert_interface__generic_generic.get")
	return g.n
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:825:6 ctxGenEGenericGenericIn")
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
	return r
}

func flow_assert_interface__generic_generic() {rt.P("fixture.go:839:6 flow_assert_interface__generic_generic")
	ctxS := source()
	ctxR := ctxGenEGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:845:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenEGenericGenericIn(ctxSIn)
	return ctxRIn
}

type flowGetter_ctrl_1__call_generic interface{ get() int }

type flowG_ctrl_1__call_generic struct{ n int }

func (g flowG_ctrl_1__call_generic) get() int {rt.P("fixture.go:856:37 flowG_ctrl_1__call_generic.get")
	return g.n
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:860:6 ctxGenCCallGenericIn")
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
	return r
}

func ctxCallCCallGeneric(ctxArg int) int {rt.P("fixture.go:874:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCCallGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__call_generic() {rt.P("fixture.go:880:6 ctrl_1__call_generic")
	ctxS := source()
	ctxR := ctxCallCCallGeneric(ctxS)
	sink(ctxR)
}

type flowGetter_ctrl_1__call_iface interface{ get() int }

type flowG_ctrl_1__call_iface struct{ n int }

func (g flowG_ctrl_1__call_iface) get() int {rt.P("fixture.go:890:35 flowG_ctrl_1__call_iface.get")
	return g.n
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) int }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:898:28 ctxImplCCallIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__call_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__call_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctxCallCCallIface(ctxArg int) int {rt.P("fixture.go:911:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__call_iface() {rt.P("fixture.go:918:6 ctrl_1__call_iface")
	ctxS := source()
	ctxR := ctxCallCCallIface(ctxS)
	sink(ctxR)
}

type flowGetter_ctrl_1__call_closure interface{ get() int }

type flowG_ctrl_1__call_closure struct{ n int }

func (g flowG_ctrl_1__call_closure) get() int {rt.P("fixture.go:928:37 flowG_ctrl_1__call_closure.get")
	return g.n
}

func ctxCallCCallClosure(ctxArg int) int {rt.P("fixture.go:932:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:934:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__call_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__call_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__call_closure() {rt.P("fixture.go:950:6 ctrl_1__call_closure")
	ctxS := source()
	ctxR := ctxCallCCallClosure(ctxS)
	sink(ctxR)
}

type flowGetter_ctrl_1__generic_call interface{ get() int }

type flowG_ctrl_1__generic_call struct{ n int }

func (g flowG_ctrl_1__generic_call) get() int {rt.P("fixture.go:960:37 flowG_ctrl_1__generic_call.get")
	return g.n
}

func ctxCallCGenericCallIn(ctxSrc int) int {rt.P("fixture.go:964:6 ctxCallCGenericCallIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__generic_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__generic_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__generic_call() {rt.P("fixture.go:977:6 ctrl_1__generic_call")
	ctxS := source()
	ctxR := ctxGenCGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:983:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallCGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowGetter_ctrl_1__generic_iface interface{ get() int }

type flowG_ctrl_1__generic_iface struct{ n int }

func (g flowG_ctrl_1__generic_iface) get() int {rt.P("fixture.go:994:38 flowG_ctrl_1__generic_iface.get")
	return g.n
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) int }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1002:31 ctxImplCGenericIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__generic_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__generic_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__generic_iface() {rt.P("fixture.go:1015:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxR := ctxGenCGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1021:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowGetter_ctrl_1__generic_closure interface{ get() int }

type flowG_ctrl_1__generic_closure struct{ n int }

func (g flowG_ctrl_1__generic_closure) get() int {rt.P("fixture.go:1033:40 flowG_ctrl_1__generic_closure.get")
	return g.n
}

func ctrl_1__generic_closure() {rt.P("fixture.go:1037:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxR := ctxGenCGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1043:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1046:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__generic_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__generic_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowGetter_ctrl_1__iface_call interface{ get() int }

type flowG_ctrl_1__iface_call struct{ n int }

func (g flowG_ctrl_1__iface_call) get() int {rt.P("fixture.go:1066:35 flowG_ctrl_1__iface_call.get")
	return g.n
}

func ctxCallCIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:1070:6 ctxCallCIfaceCallIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type ctxRunnerCIfaceCall interface{ Run(src int) int }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:1087:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallCIfaceCallIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_call() {rt.P("fixture.go:1093:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__iface_generic interface{ get() int }

type flowG_ctrl_1__iface_generic struct{ n int }

func (g flowG_ctrl_1__iface_generic) get() int {rt.P("fixture.go:1104:38 flowG_ctrl_1__iface_generic.get")
	return g.n
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1108:6 ctxGenCIfaceGenericIn")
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
	return r
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) int }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:1126:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_generic() {rt.P("fixture.go:1132:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__iface_closure interface{ get() int }

type flowG_ctrl_1__iface_closure struct{ n int }

func (g flowG_ctrl_1__iface_closure) get() int {rt.P("fixture.go:1143:38 flowG_ctrl_1__iface_closure.get")
	return g.n
}

type ctxRunnerCIfaceClosure interface{ Run(src int) int }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:1151:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1153:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__iface_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__iface_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__iface_closure() {rt.P("fixture.go:1169:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__closure_call interface{ get() int }

type flowG_ctrl_1__closure_call struct{ n int }

func (g flowG_ctrl_1__closure_call) get() int {rt.P("fixture.go:1180:37 flowG_ctrl_1__closure_call.get")
	return g.n
}

func ctxCallCClosureCallIn(ctxSrc int) int {rt.P("fixture.go:1184:6 ctxCallCClosureCallIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__closure_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__closure_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__closure_call() {rt.P("fixture.go:1197:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1199:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallCClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_ctrl_1__closure_generic interface{ get() int }

type flowG_ctrl_1__closure_generic struct{ n int }

func (g flowG_ctrl_1__closure_generic) get() int {rt.P("fixture.go:1212:40 flowG_ctrl_1__closure_generic.get")
	return g.n
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1216:6 ctxGenCClosureGenericIn")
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
	return r
}

func ctrl_1__closure_generic() {rt.P("fixture.go:1230:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1232:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenCClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_ctrl_1__closure_iface interface{ get() int }

type flowG_ctrl_1__closure_iface struct{ n int }

func (g flowG_ctrl_1__closure_iface) get() int {rt.P("fixture.go:1245:38 flowG_ctrl_1__closure_iface.get")
	return g.n
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) int }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1253:31 ctxImplCClosureIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__closure_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__closure_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__closure_iface() {rt.P("fixture.go:1266:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1268:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_ctrl_1__field_closure interface{ get() int }

type flowG_ctrl_1__field_closure struct{ n int }

func (g flowG_ctrl_1__field_closure) get() int {rt.P("fixture.go:1282:38 flowG_ctrl_1__field_closure.get")
	return g.n
}

type ctxBoxCFieldClosure struct{ f int }

func (ctxB *ctxBoxCFieldClosure) Run(ctxArg int) {rt.P("fixture.go:1288:34 ctxBoxCFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1290:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__field_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__field_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func ctrl_1__field_closure() {rt.P("fixture.go:1306:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_ctrl_1__closure_field interface{ get() int }

type flowG_ctrl_1__closure_field struct{ n int }

func (g flowG_ctrl_1__closure_field) get() int {rt.P("fixture.go:1318:38 flowG_ctrl_1__closure_field.get")
	return g.n
}

type ctxBoxCClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxCClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1324:38 ctxBoxCClosureFieldIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__closure_field{n: x}
	s, ok := i.(flowGetter_ctrl_1__closure_field)
	r := -5
	if ok {
		r = s.get()
	}
	ctxBIn.f = r
}

func ctrl_1__closure_field() {rt.P("fixture.go:1337:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1339:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_ctrl_1__field_iface interface{ get() int }

type flowG_ctrl_1__field_iface struct{ n int }

func (g flowG_ctrl_1__field_iface) get() int {rt.P("fixture.go:1354:36 flowG_ctrl_1__field_iface.get")
	return g.n
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) int }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1362:29 ctxImplCFieldIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__field_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__field_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type ctxBoxCFieldIface struct{ f int }

func (ctxB *ctxBoxCFieldIface) Run(ctxArg int) {rt.P("fixture.go:1377:32 ctxBoxCFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func ctrl_1__field_iface() {rt.P("fixture.go:1384:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_ctrl_1__iface_field interface{ get() int }

type flowG_ctrl_1__iface_field struct{ n int }

func (g flowG_ctrl_1__iface_field) get() int {rt.P("fixture.go:1396:36 flowG_ctrl_1__iface_field.get")
	return g.n
}

type ctxBoxCIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxCIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1402:36 ctxBoxCIfaceFieldIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_field{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_field)
	r := -5
	if ok {
		r = s.get()
	}
	ctxBIn.f = r
}

type ctxRunnerCIfaceField interface{ Run(src int) int }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) int {rt.P("fixture.go:1419:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func ctrl_1__iface_field() {rt.P("fixture.go:1427:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__ref_closure interface{ get() int }

type flowG_ctrl_1__ref_closure struct{ n int }

func (g flowG_ctrl_1__ref_closure) get() int {rt.P("fixture.go:1438:36 flowG_ctrl_1__ref_closure.get")
	return g.n
}

func ctxOutCRefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:1442:6 ctxOutCRefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1444:13 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__ref_closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__ref_closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1460:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowGetter_ctrl_1__closure_ref interface{ get() int }

type flowG_ctrl_1__closure_ref struct{ n int }

func (g flowG_ctrl_1__closure_ref) get() int {rt.P("fixture.go:1472:36 flowG_ctrl_1__closure_ref.get")
	return g.n
}

func ctxOutCClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1476:6 ctxOutCClosureRefIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__closure_ref{n: x}
	s, ok := i.(flowGetter_ctrl_1__closure_ref)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxOIn = r
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1489:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1491:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutCClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_ctrl_1__ref_iface interface{ get() int }

type flowG_ctrl_1__ref_iface struct{ n int }

func (g flowG_ctrl_1__ref_iface) get() int {rt.P("fixture.go:1506:34 flowG_ctrl_1__ref_iface.get")
	return g.n
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) int }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1514:27 ctxImplCRefIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__ref_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__ref_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctxOutCRefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:1527:6 ctxOutCRefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1534:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowGetter_ctrl_1__iface_ref interface{ get() int }

type flowG_ctrl_1__iface_ref struct{ n int }

func (g flowG_ctrl_1__iface_ref) get() int {rt.P("fixture.go:1546:34 flowG_ctrl_1__iface_ref.get")
	return g.n
}

func ctxOutCIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1550:6 ctxOutCIfaceRefIn")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_ref{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_ref)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxOIn = r
}

type ctxRunnerCIfaceRef interface{ Run(src int) int }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:1567:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutCIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1575:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__closure_closure interface{ get() int }

type flowG_ctrl_1__closure_closure struct{ n int }

func (g flowG_ctrl_1__closure_closure) get() int {rt.P("fixture.go:1586:40 flowG_ctrl_1__closure_closure.get")
	return g.n
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1590:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1592:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:1594:14 func-lit")
			x := 10
			u := ctxSrc
			_ = u
			var i any = flowG_ctrl_1__closure_closure{n: x}
			s, ok := i.(flowGetter_ctrl_1__closure_closure)
			r := -5
			if ok {
				r = s.get()
			}
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_ctrl_1__iface_iface interface{ get() int }

type flowG_ctrl_1__iface_iface struct{ n int }

func (g flowG_ctrl_1__iface_iface) get() int {rt.P("fixture.go:1617:36 flowG_ctrl_1__iface_iface.get")
	return g.n
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) int }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1625:29 ctxImplCIfaceIfaceIn.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface_iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface_iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type ctxRunnerCIfaceIface interface{ Run(src int) int }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:1642:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1649:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__generic_generic interface{ get() int }

type flowG_ctrl_1__generic_generic struct{ n int }

func (g flowG_ctrl_1__generic_generic) get() int {rt.P("fixture.go:1660:40 flowG_ctrl_1__generic_generic.get")
	return g.n
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1664:6 ctxGenCGenericGenericIn")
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
	return r
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1678:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxR := ctxGenCGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1684:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenCGenericGenericIn(ctxSIn)
	return ctxRIn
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
}
