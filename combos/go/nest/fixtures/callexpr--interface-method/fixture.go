package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__call_generic interface{ add(n int) int }

type flowImplflow_iface_receiver__call_generic struct{ base int }

func (a flowImplflow_iface_receiver__call_generic) add(n int) int {rt.P("fixture.go:17:52 flowImplflow_iface_receiver__call_generic.add")
	return a.base + n
}

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:21:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__call_generic = flowImplflow_iface_receiver__call_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:31:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_iface_receiver__call_generic() {rt.P("fixture.go:36:6 flow_iface_receiver__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

type flowAdderflow_iface_receiver__call_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__call_iface struct{ base int }

func (a flowImplflow_iface_receiver__call_iface) add(n int) int {rt.P("fixture.go:45:50 flowImplflow_iface_receiver__call_iface.add")
	return a.base + n
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:53:28 ctxImplECallIfaceIn.Run")
	var s flowAdderflow_iface_receiver__call_iface = flowImplflow_iface_receiver__call_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:62:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_iface_receiver__call_iface() {rt.P("fixture.go:68:6 flow_iface_receiver__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

type flowAdderflow_iface_receiver__call_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__call_closure struct{ base int }

func (a flowImplflow_iface_receiver__call_closure) add(n int) int {rt.P("fixture.go:77:52 flowImplflow_iface_receiver__call_closure.add")
	return a.base + n
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:81:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:83:13 func-lit")
		var s flowAdderflow_iface_receiver__call_closure = flowImplflow_iface_receiver__call_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

func flow_iface_receiver__call_closure() {rt.P("fixture.go:94:6 flow_iface_receiver__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

type flowAdderflow_iface_receiver__generic_call interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_call struct{ base int }

func (a flowImplflow_iface_receiver__generic_call) add(n int) int {rt.P("fixture.go:103:52 flowImplflow_iface_receiver__generic_call.add")
	return a.base + n
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:107:6 ctxCallEGenericCallIn")
	var s flowAdderflow_iface_receiver__generic_call = flowImplflow_iface_receiver__generic_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__generic_call() {rt.P("fixture.go:116:6 flow_iface_receiver__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:121:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

type flowAdderflow_iface_receiver__generic_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_iface struct{ base int }

func (a flowImplflow_iface_receiver__generic_iface) add(n int) int {rt.P("fixture.go:131:53 flowImplflow_iface_receiver__generic_iface.add")
	return a.base + n
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:139:31 ctxImplEGenericIfaceIn.Run")
	var s flowAdderflow_iface_receiver__generic_iface = flowImplflow_iface_receiver__generic_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__generic_iface() {rt.P("fixture.go:148:6 flow_iface_receiver__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:153:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderflow_iface_receiver__generic_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_closure struct{ base int }

func (a flowImplflow_iface_receiver__generic_closure) add(n int) int {rt.P("fixture.go:164:55 flowImplflow_iface_receiver__generic_closure.add")
	return a.base + n
}

func flow_iface_receiver__generic_closure() {rt.P("fixture.go:168:6 flow_iface_receiver__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:173:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:176:13 func-lit")
		var s flowAdderflow_iface_receiver__generic_closure = flowImplflow_iface_receiver__generic_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

type flowAdderflow_iface_receiver__iface_call interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_call struct{ base int }

func (a flowImplflow_iface_receiver__iface_call) add(n int) int {rt.P("fixture.go:191:50 flowImplflow_iface_receiver__iface_call.add")
	return a.base + n
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:195:6 ctxCallEIfaceCallIn")
	var s flowAdderflow_iface_receiver__iface_call = flowImplflow_iface_receiver__iface_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:208:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_iface_receiver__iface_call() {rt.P("fixture.go:213:6 flow_iface_receiver__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__iface_generic interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_generic struct{ base int }

func (a flowImplflow_iface_receiver__iface_generic) add(n int) int {rt.P("fixture.go:223:53 flowImplflow_iface_receiver__iface_generic.add")
	return a.base + n
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:227:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__iface_generic = flowImplflow_iface_receiver__iface_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:241:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_iface_receiver__iface_generic() {rt.P("fixture.go:246:6 flow_iface_receiver__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__iface_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_closure struct{ base int }

func (a flowImplflow_iface_receiver__iface_closure) add(n int) int {rt.P("fixture.go:256:53 flowImplflow_iface_receiver__iface_closure.add")
	return a.base + n
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:264:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:266:13 func-lit")
		var s flowAdderflow_iface_receiver__iface_closure = flowImplflow_iface_receiver__iface_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

func flow_iface_receiver__iface_closure() {rt.P("fixture.go:277:6 flow_iface_receiver__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__closure_call interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_call struct{ base int }

func (a flowImplflow_iface_receiver__closure_call) add(n int) int {rt.P("fixture.go:287:52 flowImplflow_iface_receiver__closure_call.add")
	return a.base + n
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:291:6 ctxCallEClosureCallIn")
	var s flowAdderflow_iface_receiver__closure_call = flowImplflow_iface_receiver__closure_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__closure_call() {rt.P("fixture.go:300:6 flow_iface_receiver__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:302:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__closure_generic interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_generic struct{ base int }

func (a flowImplflow_iface_receiver__closure_generic) add(n int) int {rt.P("fixture.go:313:55 flowImplflow_iface_receiver__closure_generic.add")
	return a.base + n
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:317:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__closure_generic = flowImplflow_iface_receiver__closure_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__closure_generic() {rt.P("fixture.go:327:6 flow_iface_receiver__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:329:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__closure_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_iface struct{ base int }

func (a flowImplflow_iface_receiver__closure_iface) add(n int) int {rt.P("fixture.go:340:53 flowImplflow_iface_receiver__closure_iface.add")
	return a.base + n
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:348:31 ctxImplEClosureIfaceIn.Run")
	var s flowAdderflow_iface_receiver__closure_iface = flowImplflow_iface_receiver__closure_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__closure_iface() {rt.P("fixture.go:357:6 flow_iface_receiver__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:359:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__field_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__field_closure struct{ base int }

func (a flowImplflow_iface_receiver__field_closure) add(n int) int {rt.P("fixture.go:371:53 flowImplflow_iface_receiver__field_closure.add")
	return a.base + n
}

type ctxBoxEFieldClosure struct{ f int }

func flow_iface_receiver__field_closure() {rt.P("fixture.go:377:6 flow_iface_receiver__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:383:13 func-lit")
		var s flowAdderflow_iface_receiver__field_closure = flowImplflow_iface_receiver__field_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

type flowAdderflow_iface_receiver__closure_field interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_field struct{ base int }

func (a flowImplflow_iface_receiver__closure_field) add(n int) int {rt.P("fixture.go:398:53 flowImplflow_iface_receiver__closure_field.add")
	return a.base + n
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_iface_receiver__closure_field() {rt.P("fixture.go:404:6 flow_iface_receiver__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:406:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		var s flowAdderflow_iface_receiver__closure_field = flowImplflow_iface_receiver__closure_field{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__field_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__field_iface struct{ base int }

func (a flowImplflow_iface_receiver__field_iface) add(n int) int {rt.P("fixture.go:425:51 flowImplflow_iface_receiver__field_iface.add")
	return a.base + n
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:433:29 ctxImplEFieldIfaceIn.Run")
	var s flowAdderflow_iface_receiver__field_iface = flowImplflow_iface_receiver__field_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxBoxEFieldIface struct{ f int }

func flow_iface_receiver__field_iface() {rt.P("fixture.go:444:6 flow_iface_receiver__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderflow_iface_receiver__iface_field interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_field struct{ base int }

func (a flowImplflow_iface_receiver__iface_field) add(n int) int {rt.P("fixture.go:458:51 flowImplflow_iface_receiver__iface_field.add")
	return a.base + n
}

type ctxBoxEIfaceFieldIn struct{ f int }

type ctxRunnerEIfaceField interface{ Run(src int) }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:468:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	var s flowAdderflow_iface_receiver__iface_field = flowImplflow_iface_receiver__iface_field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__iface_field() {rt.P("fixture.go:481:6 flow_iface_receiver__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__ref_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__ref_closure struct{ base int }

func (a flowImplflow_iface_receiver__ref_closure) add(n int) int {rt.P("fixture.go:491:51 flowImplflow_iface_receiver__ref_closure.add")
	return a.base + n
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:495:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_iface_receiver__ref_closure() {rt.P("fixture.go:499:6 flow_iface_receiver__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:505:13 func-lit")
		var s flowAdderflow_iface_receiver__ref_closure = flowImplflow_iface_receiver__ref_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

type flowAdderflow_iface_receiver__closure_ref interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_ref struct{ base int }

func (a flowImplflow_iface_receiver__closure_ref) add(n int) int {rt.P("fixture.go:520:51 flowImplflow_iface_receiver__closure_ref.add")
	return a.base + n
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:524:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_iface_receiver__closure_ref() {rt.P("fixture.go:528:6 flow_iface_receiver__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:530:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		var s flowAdderflow_iface_receiver__closure_ref = flowImplflow_iface_receiver__closure_ref{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__ref_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__ref_iface struct{ base int }

func (a flowImplflow_iface_receiver__ref_iface) add(n int) int {rt.P("fixture.go:549:49 flowImplflow_iface_receiver__ref_iface.add")
	return a.base + n
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:557:27 ctxImplERefIfaceIn.Run")
	var s flowAdderflow_iface_receiver__ref_iface = flowImplflow_iface_receiver__ref_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:566:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_iface_receiver__ref_iface() {rt.P("fixture.go:570:6 flow_iface_receiver__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderflow_iface_receiver__iface_ref interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_ref struct{ base int }

func (a flowImplflow_iface_receiver__iface_ref) add(n int) int {rt.P("fixture.go:584:49 flowImplflow_iface_receiver__iface_ref.add")
	return a.base + n
}

func ctxStoreEIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:588:6 ctxStoreEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerEIfaceRef interface{ Run(src int) }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) {rt.P("fixture.go:596:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	var s flowAdderflow_iface_receiver__iface_ref = flowImplflow_iface_receiver__iface_ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__iface_ref() {rt.P("fixture.go:609:6 flow_iface_receiver__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__closure_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_closure struct{ base int }

func (a flowImplflow_iface_receiver__closure_closure) add(n int) int {rt.P("fixture.go:619:55 flowImplflow_iface_receiver__closure_closure.add")
	return a.base + n
}

func flow_iface_receiver__closure_closure() {rt.P("fixture.go:623:6 flow_iface_receiver__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:625:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:627:14 func-lit")
			var s flowAdderflow_iface_receiver__closure_closure = flowImplflow_iface_receiver__closure_closure{base: ctxSrc}
			n := 20
			u := 30
			_ = u
			r := s.add(n)
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__iface_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_iface struct{ base int }

func (a flowImplflow_iface_receiver__iface_iface) add(n int) int {rt.P("fixture.go:644:51 flowImplflow_iface_receiver__iface_iface.add")
	return a.base + n
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:652:29 ctxImplEIfaceIfaceIn.Run")
	var s flowAdderflow_iface_receiver__iface_iface = flowImplflow_iface_receiver__iface_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:665:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_iface_receiver__iface_iface() {rt.P("fixture.go:671:6 flow_iface_receiver__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__generic_generic interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_generic struct{ base int }

func (a flowImplflow_iface_receiver__generic_generic) add(n int) int {rt.P("fixture.go:681:55 flowImplflow_iface_receiver__generic_generic.add")
	return a.base + n
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:685:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__generic_generic = flowImplflow_iface_receiver__generic_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__generic_generic() {rt.P("fixture.go:695:6 flow_iface_receiver__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:700:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

type flowAdderctrl_1__call_generic interface{ add(n int) int }

type flowImplctrl_1__call_generic struct{ base int }

func (a flowImplctrl_1__call_generic) add(n int) int {rt.P("fixture.go:710:39 flowImplctrl_1__call_generic.add")
	return a.base + n
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:714:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__call_generic = flowImplctrl_1__call_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:724:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:729:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

type flowAdderctrl_1__call_iface interface{ add(n int) int }

type flowImplctrl_1__call_iface struct{ base int }

func (a flowImplctrl_1__call_iface) add(n int) int {rt.P("fixture.go:738:37 flowImplctrl_1__call_iface.add")
	return a.base + n
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:746:28 ctxImplCCallIfaceIn.Run")
	var s flowAdderctrl_1__call_iface = flowImplctrl_1__call_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxCallCCallIface(ctxArg int) {rt.P("fixture.go:755:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__call_iface() {rt.P("fixture.go:761:6 ctrl_1__call_iface")
	ctxS := source()
	ctxCallCCallIface(ctxS)
}

type flowAdderctrl_1__call_closure interface{ add(n int) int }

type flowImplctrl_1__call_closure struct{ base int }

func (a flowImplctrl_1__call_closure) add(n int) int {rt.P("fixture.go:770:39 flowImplctrl_1__call_closure.add")
	return a.base + n
}

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:774:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:776:13 func-lit")
		var s flowAdderctrl_1__call_closure = flowImplctrl_1__call_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:787:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

type flowAdderctrl_1__generic_call interface{ add(n int) int }

type flowImplctrl_1__generic_call struct{ base int }

func (a flowImplctrl_1__generic_call) add(n int) int {rt.P("fixture.go:796:39 flowImplctrl_1__generic_call.add")
	return a.base + n
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:800:6 ctxCallCGenericCallIn")
	var s flowAdderctrl_1__generic_call = flowImplctrl_1__generic_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__generic_call() {rt.P("fixture.go:809:6 ctrl_1__generic_call")
	ctxS := source()
	ctxGenCGenericCall(ctxS)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:814:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallCGenericCallIn(ctxSIn)
}

type flowAdderctrl_1__generic_iface interface{ add(n int) int }

type flowImplctrl_1__generic_iface struct{ base int }

func (a flowImplctrl_1__generic_iface) add(n int) int {rt.P("fixture.go:824:40 flowImplctrl_1__generic_iface.add")
	return a.base + n
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:832:31 ctxImplCGenericIfaceIn.Run")
	var s flowAdderctrl_1__generic_iface = flowImplctrl_1__generic_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__generic_iface() {rt.P("fixture.go:841:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxGenCGenericIface(ctxS)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:846:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderctrl_1__generic_closure interface{ add(n int) int }

type flowImplctrl_1__generic_closure struct{ base int }

func (a flowImplctrl_1__generic_closure) add(n int) int {rt.P("fixture.go:857:42 flowImplctrl_1__generic_closure.add")
	return a.base + n
}

func ctrl_1__generic_closure() {rt.P("fixture.go:861:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:866:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:869:13 func-lit")
		var s flowAdderctrl_1__generic_closure = flowImplctrl_1__generic_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

type flowAdderctrl_1__iface_call interface{ add(n int) int }

type flowImplctrl_1__iface_call struct{ base int }

func (a flowImplctrl_1__iface_call) add(n int) int {rt.P("fixture.go:884:37 flowImplctrl_1__iface_call.add")
	return a.base + n
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:888:6 ctxCallCIfaceCallIn")
	var s flowAdderctrl_1__iface_call = flowImplctrl_1__iface_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxRunnerCIfaceCall interface{ Run(src int) }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) {rt.P("fixture.go:901:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallCIfaceCallIn(ctxSIn)
}

func ctrl_1__iface_call() {rt.P("fixture.go:906:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__iface_generic interface{ add(n int) int }

type flowImplctrl_1__iface_generic struct{ base int }

func (a flowImplctrl_1__iface_generic) add(n int) int {rt.P("fixture.go:916:40 flowImplctrl_1__iface_generic.add")
	return a.base + n
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:920:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__iface_generic = flowImplctrl_1__iface_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:934:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenCIfaceGenericIn(ctxSIn)
}

func ctrl_1__iface_generic() {rt.P("fixture.go:939:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__iface_closure interface{ add(n int) int }

type flowImplctrl_1__iface_closure struct{ base int }

func (a flowImplctrl_1__iface_closure) add(n int) int {rt.P("fixture.go:949:40 flowImplctrl_1__iface_closure.add")
	return a.base + n
}

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:957:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:959:13 func-lit")
		var s flowAdderctrl_1__iface_closure = flowImplctrl_1__iface_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:970:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__closure_call interface{ add(n int) int }

type flowImplctrl_1__closure_call struct{ base int }

func (a flowImplctrl_1__closure_call) add(n int) int {rt.P("fixture.go:980:39 flowImplctrl_1__closure_call.add")
	return a.base + n
}

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:984:6 ctxCallCClosureCallIn")
	var s flowAdderctrl_1__closure_call = flowImplctrl_1__closure_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__closure_call() {rt.P("fixture.go:993:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:995:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderctrl_1__closure_generic interface{ add(n int) int }

type flowImplctrl_1__closure_generic struct{ base int }

func (a flowImplctrl_1__closure_generic) add(n int) int {rt.P("fixture.go:1006:42 flowImplctrl_1__closure_generic.add")
	return a.base + n
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1010:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__closure_generic = flowImplctrl_1__closure_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:1020:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1022:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderctrl_1__closure_iface interface{ add(n int) int }

type flowImplctrl_1__closure_iface struct{ base int }

func (a flowImplctrl_1__closure_iface) add(n int) int {rt.P("fixture.go:1033:40 flowImplctrl_1__closure_iface.add")
	return a.base + n
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1041:31 ctxImplCClosureIfaceIn.Run")
	var s flowAdderctrl_1__closure_iface = flowImplctrl_1__closure_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__closure_iface() {rt.P("fixture.go:1050:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1052:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAdderctrl_1__field_closure interface{ add(n int) int }

type flowImplctrl_1__field_closure struct{ base int }

func (a flowImplctrl_1__field_closure) add(n int) int {rt.P("fixture.go:1064:40 flowImplctrl_1__field_closure.add")
	return a.base + n
}

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:1070:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1076:13 func-lit")
		var s flowAdderctrl_1__field_closure = flowImplctrl_1__field_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

type flowAdderctrl_1__closure_field interface{ add(n int) int }

type flowImplctrl_1__closure_field struct{ base int }

func (a flowImplctrl_1__closure_field) add(n int) int {rt.P("fixture.go:1091:40 flowImplctrl_1__closure_field.add")
	return a.base + n
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:1097:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1099:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		var s flowAdderctrl_1__closure_field = flowImplctrl_1__closure_field{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderctrl_1__field_iface interface{ add(n int) int }

type flowImplctrl_1__field_iface struct{ base int }

func (a flowImplctrl_1__field_iface) add(n int) int {rt.P("fixture.go:1118:38 flowImplctrl_1__field_iface.add")
	return a.base + n
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1126:29 ctxImplCFieldIfaceIn.Run")
	var s flowAdderctrl_1__field_iface = flowImplctrl_1__field_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxBoxCFieldIface struct{ f int }

func ctrl_1__field_iface() {rt.P("fixture.go:1137:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderctrl_1__iface_field interface{ add(n int) int }

type flowImplctrl_1__iface_field struct{ base int }

func (a flowImplctrl_1__iface_field) add(n int) int {rt.P("fixture.go:1151:38 flowImplctrl_1__iface_field.add")
	return a.base + n
}

type ctxBoxCIfaceFieldIn struct{ f int }

type ctxRunnerCIfaceField interface{ Run(src int) }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:1161:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	var s flowAdderctrl_1__iface_field = flowImplctrl_1__iface_field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__iface_field() {rt.P("fixture.go:1174:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__ref_closure interface{ add(n int) int }

type flowImplctrl_1__ref_closure struct{ base int }

func (a flowImplctrl_1__ref_closure) add(n int) int {rt.P("fixture.go:1184:38 flowImplctrl_1__ref_closure.add")
	return a.base + n
}

func ctxStoreCRefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:1188:6 ctxStoreCRefClosure")
	*ctxP = ctxV
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1192:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1198:13 func-lit")
		var s flowAdderctrl_1__ref_closure = flowImplctrl_1__ref_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxClIn()
}

type flowAdderctrl_1__closure_ref interface{ add(n int) int }

type flowImplctrl_1__closure_ref struct{ base int }

func (a flowImplctrl_1__closure_ref) add(n int) int {rt.P("fixture.go:1213:38 flowImplctrl_1__closure_ref.add")
	return a.base + n
}

func ctxStoreCClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1217:6 ctxStoreCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1221:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1223:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		var s flowAdderctrl_1__closure_ref = flowImplctrl_1__closure_ref{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderctrl_1__ref_iface interface{ add(n int) int }

type flowImplctrl_1__ref_iface struct{ base int }

func (a flowImplctrl_1__ref_iface) add(n int) int {rt.P("fixture.go:1242:36 flowImplctrl_1__ref_iface.add")
	return a.base + n
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1250:27 ctxImplCRefIfaceIn.Run")
	var s flowAdderctrl_1__ref_iface = flowImplctrl_1__ref_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxStoreCRefIface(ctxP *int, ctxV int) {rt.P("fixture.go:1259:6 ctxStoreCRefIface")
	*ctxP = ctxV
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1263:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderctrl_1__iface_ref interface{ add(n int) int }

type flowImplctrl_1__iface_ref struct{ base int }

func (a flowImplctrl_1__iface_ref) add(n int) int {rt.P("fixture.go:1277:36 flowImplctrl_1__iface_ref.add")
	return a.base + n
}

func ctxStoreCIfaceRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:1281:6 ctxStoreCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerCIfaceRef interface{ Run(src int) }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) {rt.P("fixture.go:1289:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxStoreCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	var s flowAdderctrl_1__iface_ref = flowImplctrl_1__iface_ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1302:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__closure_closure interface{ add(n int) int }

type flowImplctrl_1__closure_closure struct{ base int }

func (a flowImplctrl_1__closure_closure) add(n int) int {rt.P("fixture.go:1312:42 flowImplctrl_1__closure_closure.add")
	return a.base + n
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1316:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1318:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1320:14 func-lit")
			var s flowAdderctrl_1__closure_closure = flowImplctrl_1__closure_closure{base: 10}
			n := 20
			u := ctxSrc
			_ = u
			r := s.add(n)
			sink(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAdderctrl_1__iface_iface interface{ add(n int) int }

type flowImplctrl_1__iface_iface struct{ base int }

func (a flowImplctrl_1__iface_iface) add(n int) int {rt.P("fixture.go:1337:38 flowImplctrl_1__iface_iface.add")
	return a.base + n
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1345:29 ctxImplCIfaceIfaceIn.Run")
	var s flowAdderctrl_1__iface_iface = flowImplctrl_1__iface_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type ctxRunnerCIfaceIface interface{ Run(src int) }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) {rt.P("fixture.go:1358:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1364:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__generic_generic interface{ add(n int) int }

type flowImplctrl_1__generic_generic struct{ base int }

func (a flowImplctrl_1__generic_generic) add(n int) int {rt.P("fixture.go:1374:42 flowImplctrl_1__generic_generic.add")
	return a.base + n
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1378:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__generic_generic = flowImplctrl_1__generic_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1388:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxGenCGenericGeneric(ctxS)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:1393:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenCGenericGenericIn(ctxSIn)
}

type flowAdderflow_iface_receiver_string__call_generic interface{ add(n string) string }

type flowImplflow_iface_receiver_string__call_generic struct{ base string }

func (a flowImplflow_iface_receiver_string__call_generic) add(n string) string {rt.P("fixture.go:1403:59 flowImplflow_iface_receiver_string__call_generic.add")
	return a.base + n
}

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1407:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderflow_iface_receiver_string__call_generic = flowImplflow_iface_receiver_string__call_generic{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1417:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_iface_receiver_string__call_generic() {rt.P("fixture.go:1422:6 flow_iface_receiver_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

type flowAdderflow_iface_receiver_string__call_iface interface{ add(n string) string }

type flowImplflow_iface_receiver_string__call_iface struct{ base string }

func (a flowImplflow_iface_receiver_string__call_iface) add(n string) string {rt.P("fixture.go:1431:57 flowImplflow_iface_receiver_string__call_iface.add")
	return a.base + n
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1439:29 ctxImplSECallIfaceIn.Run")
	var s flowAdderflow_iface_receiver_string__call_iface = flowImplflow_iface_receiver_string__call_iface{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1448:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_iface_receiver_string__call_iface() {rt.P("fixture.go:1454:6 flow_iface_receiver_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

type flowAdderflow_iface_receiver_string__call_closure interface{ add(n string) string }

type flowImplflow_iface_receiver_string__call_closure struct{ base string }

func (a flowImplflow_iface_receiver_string__call_closure) add(n string) string {rt.P("fixture.go:1463:59 flowImplflow_iface_receiver_string__call_closure.add")
	return a.base + n
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1467:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1469:13 func-lit")
		var s flowAdderflow_iface_receiver_string__call_closure = flowImplflow_iface_receiver_string__call_closure{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

func flow_iface_receiver_string__call_closure() {rt.P("fixture.go:1480:6 flow_iface_receiver_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

type flowAdderflow_iface_receiver_string__generic_call interface{ add(n string) string }

type flowImplflow_iface_receiver_string__generic_call struct{ base string }

func (a flowImplflow_iface_receiver_string__generic_call) add(n string) string {rt.P("fixture.go:1489:59 flowImplflow_iface_receiver_string__generic_call.add")
	return a.base + n
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1493:6 ctxCallSEGenericCallIn")
	var s flowAdderflow_iface_receiver_string__generic_call = flowImplflow_iface_receiver_string__generic_call{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__generic_call() {rt.P("fixture.go:1502:6 flow_iface_receiver_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1507:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

type flowAdderflow_iface_receiver_string__generic_iface interface{ add(n string) string }

type flowImplflow_iface_receiver_string__generic_iface struct{ base string }

func (a flowImplflow_iface_receiver_string__generic_iface) add(n string) string {rt.P("fixture.go:1517:60 flowImplflow_iface_receiver_string__generic_iface.add")
	return a.base + n
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1525:32 ctxImplSEGenericIfaceIn.Run")
	var s flowAdderflow_iface_receiver_string__generic_iface = flowImplflow_iface_receiver_string__generic_iface{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__generic_iface() {rt.P("fixture.go:1534:6 flow_iface_receiver_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1539:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderflow_iface_receiver_string__generic_closure interface{ add(n string) string }

type flowImplflow_iface_receiver_string__generic_closure struct{ base string }

func (a flowImplflow_iface_receiver_string__generic_closure) add(n string) string {rt.P("fixture.go:1550:62 flowImplflow_iface_receiver_string__generic_closure.add")
	return a.base + n
}

func flow_iface_receiver_string__generic_closure() {rt.P("fixture.go:1554:6 flow_iface_receiver_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1559:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1562:13 func-lit")
		var s flowAdderflow_iface_receiver_string__generic_closure = flowImplflow_iface_receiver_string__generic_closure{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAdderflow_iface_receiver_string__iface_call interface{ add(n string) string }

type flowImplflow_iface_receiver_string__iface_call struct{ base string }

func (a flowImplflow_iface_receiver_string__iface_call) add(n string) string {rt.P("fixture.go:1577:57 flowImplflow_iface_receiver_string__iface_call.add")
	return a.base + n
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1581:6 ctxCallSEIfaceCallIn")
	var s flowAdderflow_iface_receiver_string__iface_call = flowImplflow_iface_receiver_string__iface_call{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1594:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_iface_receiver_string__iface_call() {rt.P("fixture.go:1599:6 flow_iface_receiver_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver_string__iface_generic interface{ add(n string) string }

type flowImplflow_iface_receiver_string__iface_generic struct{ base string }

func (a flowImplflow_iface_receiver_string__iface_generic) add(n string) string {rt.P("fixture.go:1609:60 flowImplflow_iface_receiver_string__iface_generic.add")
	return a.base + n
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1613:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderflow_iface_receiver_string__iface_generic = flowImplflow_iface_receiver_string__iface_generic{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1627:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_iface_receiver_string__iface_generic() {rt.P("fixture.go:1632:6 flow_iface_receiver_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver_string__iface_closure interface{ add(n string) string }

type flowImplflow_iface_receiver_string__iface_closure struct{ base string }

func (a flowImplflow_iface_receiver_string__iface_closure) add(n string) string {rt.P("fixture.go:1642:60 flowImplflow_iface_receiver_string__iface_closure.add")
	return a.base + n
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1650:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1652:13 func-lit")
		var s flowAdderflow_iface_receiver_string__iface_closure = flowImplflow_iface_receiver_string__iface_closure{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

func flow_iface_receiver_string__iface_closure() {rt.P("fixture.go:1663:6 flow_iface_receiver_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver_string__closure_call interface{ add(n string) string }

type flowImplflow_iface_receiver_string__closure_call struct{ base string }

func (a flowImplflow_iface_receiver_string__closure_call) add(n string) string {rt.P("fixture.go:1673:59 flowImplflow_iface_receiver_string__closure_call.add")
	return a.base + n
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1677:6 ctxCallSEClosureCallIn")
	var s flowAdderflow_iface_receiver_string__closure_call = flowImplflow_iface_receiver_string__closure_call{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__closure_call() {rt.P("fixture.go:1686:6 flow_iface_receiver_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1688:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver_string__closure_generic interface{ add(n string) string }

type flowImplflow_iface_receiver_string__closure_generic struct{ base string }

func (a flowImplflow_iface_receiver_string__closure_generic) add(n string) string {rt.P("fixture.go:1699:62 flowImplflow_iface_receiver_string__closure_generic.add")
	return a.base + n
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1703:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderflow_iface_receiver_string__closure_generic = flowImplflow_iface_receiver_string__closure_generic{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__closure_generic() {rt.P("fixture.go:1713:6 flow_iface_receiver_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1715:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver_string__closure_iface interface{ add(n string) string }

type flowImplflow_iface_receiver_string__closure_iface struct{ base string }

func (a flowImplflow_iface_receiver_string__closure_iface) add(n string) string {rt.P("fixture.go:1726:60 flowImplflow_iface_receiver_string__closure_iface.add")
	return a.base + n
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1734:32 ctxImplSEClosureIfaceIn.Run")
	var s flowAdderflow_iface_receiver_string__closure_iface = flowImplflow_iface_receiver_string__closure_iface{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__closure_iface() {rt.P("fixture.go:1743:6 flow_iface_receiver_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1745:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver_string__field_closure interface{ add(n string) string }

type flowImplflow_iface_receiver_string__field_closure struct{ base string }

func (a flowImplflow_iface_receiver_string__field_closure) add(n string) string {rt.P("fixture.go:1757:60 flowImplflow_iface_receiver_string__field_closure.add")
	return a.base + n
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_iface_receiver_string__field_closure() {rt.P("fixture.go:1763:6 flow_iface_receiver_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1769:13 func-lit")
		var s flowAdderflow_iface_receiver_string__field_closure = flowImplflow_iface_receiver_string__field_closure{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAdderflow_iface_receiver_string__closure_field interface{ add(n string) string }

type flowImplflow_iface_receiver_string__closure_field struct{ base string }

func (a flowImplflow_iface_receiver_string__closure_field) add(n string) string {rt.P("fixture.go:1784:60 flowImplflow_iface_receiver_string__closure_field.add")
	return a.base + n
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_iface_receiver_string__closure_field() {rt.P("fixture.go:1790:6 flow_iface_receiver_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1792:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		var s flowAdderflow_iface_receiver_string__closure_field = flowImplflow_iface_receiver_string__closure_field{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver_string__field_iface interface{ add(n string) string }

type flowImplflow_iface_receiver_string__field_iface struct{ base string }

func (a flowImplflow_iface_receiver_string__field_iface) add(n string) string {rt.P("fixture.go:1811:58 flowImplflow_iface_receiver_string__field_iface.add")
	return a.base + n
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1819:30 ctxImplSEFieldIfaceIn.Run")
	var s flowAdderflow_iface_receiver_string__field_iface = flowImplflow_iface_receiver_string__field_iface{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_iface_receiver_string__field_iface() {rt.P("fixture.go:1830:6 flow_iface_receiver_string__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEFieldIfaceIn = ctxImplSEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderflow_iface_receiver_string__iface_field interface{ add(n string) string }

type flowImplflow_iface_receiver_string__iface_field struct{ base string }

func (a flowImplflow_iface_receiver_string__iface_field) add(n string) string {rt.P("fixture.go:1844:58 flowImplflow_iface_receiver_string__iface_field.add")
	return a.base + n
}

type ctxBoxSEIfaceFieldIn struct{ f string }

type ctxRunnerSEIfaceField interface{ Run(src string) }

type ctxImplSEIfaceField struct{}

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1854:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	var s flowAdderflow_iface_receiver_string__iface_field = flowImplflow_iface_receiver_string__iface_field{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__iface_field() {rt.P("fixture.go:1867:6 flow_iface_receiver_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver_string__ref_closure interface{ add(n string) string }

type flowImplflow_iface_receiver_string__ref_closure struct{ base string }

func (a flowImplflow_iface_receiver_string__ref_closure) add(n string) string {rt.P("fixture.go:1877:58 flowImplflow_iface_receiver_string__ref_closure.add")
	return a.base + n
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1881:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_iface_receiver_string__ref_closure() {rt.P("fixture.go:1885:6 flow_iface_receiver_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1891:13 func-lit")
		var s flowAdderflow_iface_receiver_string__ref_closure = flowImplflow_iface_receiver_string__ref_closure{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAdderflow_iface_receiver_string__closure_ref interface{ add(n string) string }

type flowImplflow_iface_receiver_string__closure_ref struct{ base string }

func (a flowImplflow_iface_receiver_string__closure_ref) add(n string) string {rt.P("fixture.go:1906:58 flowImplflow_iface_receiver_string__closure_ref.add")
	return a.base + n
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1910:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_iface_receiver_string__closure_ref() {rt.P("fixture.go:1914:6 flow_iface_receiver_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1916:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		var s flowAdderflow_iface_receiver_string__closure_ref = flowImplflow_iface_receiver_string__closure_ref{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver_string__ref_iface interface{ add(n string) string }

type flowImplflow_iface_receiver_string__ref_iface struct{ base string }

func (a flowImplflow_iface_receiver_string__ref_iface) add(n string) string {rt.P("fixture.go:1935:56 flowImplflow_iface_receiver_string__ref_iface.add")
	return a.base + n
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1943:28 ctxImplSERefIfaceIn.Run")
	var s flowAdderflow_iface_receiver_string__ref_iface = flowImplflow_iface_receiver_string__ref_iface{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1952:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_iface_receiver_string__ref_iface() {rt.P("fixture.go:1956:6 flow_iface_receiver_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderflow_iface_receiver_string__iface_ref interface{ add(n string) string }

type flowImplflow_iface_receiver_string__iface_ref struct{ base string }

func (a flowImplflow_iface_receiver_string__iface_ref) add(n string) string {rt.P("fixture.go:1970:56 flowImplflow_iface_receiver_string__iface_ref.add")
	return a.base + n
}

func ctxStoreSEIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1974:6 ctxStoreSEIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSEIfaceRef interface{ Run(src string) }

type ctxImplSEIfaceRef struct{}

func (ctxImplSEIfaceRef) Run(ctxArg string) {rt.P("fixture.go:1982:26 ctxImplSEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSEIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	var s flowAdderflow_iface_receiver_string__iface_ref = flowImplflow_iface_receiver_string__iface_ref{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__iface_ref() {rt.P("fixture.go:1995:6 flow_iface_receiver_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver_string__closure_closure interface{ add(n string) string }

type flowImplflow_iface_receiver_string__closure_closure struct{ base string }

func (a flowImplflow_iface_receiver_string__closure_closure) add(n string) string {rt.P("fixture.go:2005:62 flowImplflow_iface_receiver_string__closure_closure.add")
	return a.base + n
}

func flow_iface_receiver_string__closure_closure() {rt.P("fixture.go:2009:6 flow_iface_receiver_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2011:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2013:14 func-lit")
			var s flowAdderflow_iface_receiver_string__closure_closure = flowImplflow_iface_receiver_string__closure_closure{base: ctxSrc}
			n := "c20"
			u := "c30"
			_ = u
			r := s.add(n)
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAdderflow_iface_receiver_string__iface_iface interface{ add(n string) string }

type flowImplflow_iface_receiver_string__iface_iface struct{ base string }

func (a flowImplflow_iface_receiver_string__iface_iface) add(n string) string {rt.P("fixture.go:2030:58 flowImplflow_iface_receiver_string__iface_iface.add")
	return a.base + n
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2038:30 ctxImplSEIfaceIfaceIn.Run")
	var s flowAdderflow_iface_receiver_string__iface_iface = flowImplflow_iface_receiver_string__iface_iface{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2051:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_iface_receiver_string__iface_iface() {rt.P("fixture.go:2057:6 flow_iface_receiver_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver_string__generic_generic interface{ add(n string) string }

type flowImplflow_iface_receiver_string__generic_generic struct{ base string }

func (a flowImplflow_iface_receiver_string__generic_generic) add(n string) string {rt.P("fixture.go:2067:62 flowImplflow_iface_receiver_string__generic_generic.add")
	return a.base + n
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2071:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderflow_iface_receiver_string__generic_generic = flowImplflow_iface_receiver_string__generic_generic{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__generic_generic() {rt.P("fixture.go:2081:6 flow_iface_receiver_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2086:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

type flowAdderctrl_2__call_generic interface{ add(n string) string }

type flowImplctrl_2__call_generic struct{ base string }

func (a flowImplctrl_2__call_generic) add(n string) string {rt.P("fixture.go:2096:39 flowImplctrl_2__call_generic.add")
	return a.base + n
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2100:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderctrl_2__call_generic = flowImplctrl_2__call_generic{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:2110:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:2115:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

type flowAdderctrl_2__call_iface interface{ add(n string) string }

type flowImplctrl_2__call_iface struct{ base string }

func (a flowImplctrl_2__call_iface) add(n string) string {rt.P("fixture.go:2124:37 flowImplctrl_2__call_iface.add")
	return a.base + n
}

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2132:29 ctxImplSCCallIfaceIn.Run")
	var s flowAdderctrl_2__call_iface = flowImplctrl_2__call_iface{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctxCallSCCallIface(ctxArg string) {rt.P("fixture.go:2141:6 ctxCallSCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCCallIfaceIn = ctxImplSCCallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__call_iface() {rt.P("fixture.go:2147:6 ctrl_2__call_iface")
	ctxS := sourceString()
	ctxCallSCCallIface(ctxS)
}

type flowAdderctrl_2__call_closure interface{ add(n string) string }

type flowImplctrl_2__call_closure struct{ base string }

func (a flowImplctrl_2__call_closure) add(n string) string {rt.P("fixture.go:2156:39 flowImplctrl_2__call_closure.add")
	return a.base + n
}

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:2160:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2162:13 func-lit")
		var s flowAdderctrl_2__call_closure = flowImplctrl_2__call_closure{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:2173:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

type flowAdderctrl_2__generic_call interface{ add(n string) string }

type flowImplctrl_2__generic_call struct{ base string }

func (a flowImplctrl_2__generic_call) add(n string) string {rt.P("fixture.go:2182:39 flowImplctrl_2__generic_call.add")
	return a.base + n
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:2186:6 ctxCallSCGenericCallIn")
	var s flowAdderctrl_2__generic_call = flowImplctrl_2__generic_call{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__generic_call() {rt.P("fixture.go:2195:6 ctrl_2__generic_call")
	ctxS := sourceString()
	ctxGenSCGenericCall(ctxS)
}

func ctxGenSCGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2200:6 ctxGenSCGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSCGenericCallIn(ctxSIn)
}

type flowAdderctrl_2__generic_iface interface{ add(n string) string }

type flowImplctrl_2__generic_iface struct{ base string }

func (a flowImplctrl_2__generic_iface) add(n string) string {rt.P("fixture.go:2210:40 flowImplctrl_2__generic_iface.add")
	return a.base + n
}

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2218:32 ctxImplSCGenericIfaceIn.Run")
	var s flowAdderctrl_2__generic_iface = flowImplctrl_2__generic_iface{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__generic_iface() {rt.P("fixture.go:2227:6 ctrl_2__generic_iface")
	ctxS := sourceString()
	ctxGenSCGenericIface(ctxS)
}

func ctxGenSCGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2232:6 ctxGenSCGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCGenericIfaceIn = ctxImplSCGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderctrl_2__generic_closure interface{ add(n string) string }

type flowImplctrl_2__generic_closure struct{ base string }

func (a flowImplctrl_2__generic_closure) add(n string) string {rt.P("fixture.go:2243:42 flowImplctrl_2__generic_closure.add")
	return a.base + n
}

func ctrl_2__generic_closure() {rt.P("fixture.go:2247:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2252:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2255:13 func-lit")
		var s flowAdderctrl_2__generic_closure = flowImplctrl_2__generic_closure{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAdderctrl_2__iface_call interface{ add(n string) string }

type flowImplctrl_2__iface_call struct{ base string }

func (a flowImplctrl_2__iface_call) add(n string) string {rt.P("fixture.go:2270:37 flowImplctrl_2__iface_call.add")
	return a.base + n
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:2274:6 ctxCallSCIfaceCallIn")
	var s flowAdderctrl_2__iface_call = flowImplctrl_2__iface_call{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxRunnerSCIfaceCall interface{ Run(src string) }

type ctxImplSCIfaceCall struct{}

func (ctxImplSCIfaceCall) Run(ctxArg string) {rt.P("fixture.go:2287:27 ctxImplSCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSCIfaceCallIn(ctxSIn)
}

func ctrl_2__iface_call() {rt.P("fixture.go:2292:6 ctrl_2__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceCall = ctxImplSCIfaceCall{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_2__iface_generic interface{ add(n string) string }

type flowImplctrl_2__iface_generic struct{ base string }

func (a flowImplctrl_2__iface_generic) add(n string) string {rt.P("fixture.go:2302:40 flowImplctrl_2__iface_generic.add")
	return a.base + n
}

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2306:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderctrl_2__iface_generic = flowImplctrl_2__iface_generic{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxRunnerSCIfaceGeneric interface{ Run(src string) }

type ctxImplSCIfaceGeneric struct{}

func (ctxImplSCIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:2320:30 ctxImplSCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSCIfaceGenericIn(ctxSIn)
}

func ctrl_2__iface_generic() {rt.P("fixture.go:2325:6 ctrl_2__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceGeneric = ctxImplSCIfaceGeneric{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_2__iface_closure interface{ add(n string) string }

type flowImplctrl_2__iface_closure struct{ base string }

func (a flowImplctrl_2__iface_closure) add(n string) string {rt.P("fixture.go:2335:40 flowImplctrl_2__iface_closure.add")
	return a.base + n
}

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:2343:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2345:13 func-lit")
		var s flowAdderctrl_2__iface_closure = flowImplctrl_2__iface_closure{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:2356:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_2__closure_call interface{ add(n string) string }

type flowImplctrl_2__closure_call struct{ base string }

func (a flowImplctrl_2__closure_call) add(n string) string {rt.P("fixture.go:2366:39 flowImplctrl_2__closure_call.add")
	return a.base + n
}

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:2370:6 ctxCallSCClosureCallIn")
	var s flowAdderctrl_2__closure_call = flowImplctrl_2__closure_call{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__closure_call() {rt.P("fixture.go:2379:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2381:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderctrl_2__closure_generic interface{ add(n string) string }

type flowImplctrl_2__closure_generic struct{ base string }

func (a flowImplctrl_2__closure_generic) add(n string) string {rt.P("fixture.go:2392:42 flowImplctrl_2__closure_generic.add")
	return a.base + n
}

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2396:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderctrl_2__closure_generic = flowImplctrl_2__closure_generic{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:2406:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2408:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

type flowAdderctrl_2__closure_iface interface{ add(n string) string }

type flowImplctrl_2__closure_iface struct{ base string }

func (a flowImplctrl_2__closure_iface) add(n string) string {rt.P("fixture.go:2419:40 flowImplctrl_2__closure_iface.add")
	return a.base + n
}

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2427:32 ctxImplSCClosureIfaceIn.Run")
	var s flowAdderctrl_2__closure_iface = flowImplctrl_2__closure_iface{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__closure_iface() {rt.P("fixture.go:2436:6 ctrl_2__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2438:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSCClosureIfaceIn = ctxImplSCClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

type flowAdderctrl_2__field_closure interface{ add(n string) string }

type flowImplctrl_2__field_closure struct{ base string }

func (a flowImplctrl_2__field_closure) add(n string) string {rt.P("fixture.go:2450:40 flowImplctrl_2__field_closure.add")
	return a.base + n
}

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:2456:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2462:13 func-lit")
		var s flowAdderctrl_2__field_closure = flowImplctrl_2__field_closure{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAdderctrl_2__closure_field interface{ add(n string) string }

type flowImplctrl_2__closure_field struct{ base string }

func (a flowImplctrl_2__closure_field) add(n string) string {rt.P("fixture.go:2477:40 flowImplctrl_2__closure_field.add")
	return a.base + n
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:2483:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2485:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		var s flowAdderctrl_2__closure_field = flowImplctrl_2__closure_field{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAdderctrl_2__field_iface interface{ add(n string) string }

type flowImplctrl_2__field_iface struct{ base string }

func (a flowImplctrl_2__field_iface) add(n string) string {rt.P("fixture.go:2504:38 flowImplctrl_2__field_iface.add")
	return a.base + n
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2512:30 ctxImplSCFieldIfaceIn.Run")
	var s flowAdderctrl_2__field_iface = flowImplctrl_2__field_iface{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxBoxSCFieldIface struct{ f string }

func ctrl_2__field_iface() {rt.P("fixture.go:2523:6 ctrl_2__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCFieldIfaceIn = ctxImplSCFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderctrl_2__iface_field interface{ add(n string) string }

type flowImplctrl_2__iface_field struct{ base string }

func (a flowImplctrl_2__iface_field) add(n string) string {rt.P("fixture.go:2537:38 flowImplctrl_2__iface_field.add")
	return a.base + n
}

type ctxBoxSCIfaceFieldIn struct{ f string }

type ctxRunnerSCIfaceField interface{ Run(src string) }

type ctxImplSCIfaceField struct{}

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2547:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	var s flowAdderctrl_2__iface_field = flowImplctrl_2__iface_field{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2560:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_2__ref_closure interface{ add(n string) string }

type flowImplctrl_2__ref_closure struct{ base string }

func (a flowImplctrl_2__ref_closure) add(n string) string {rt.P("fixture.go:2570:38 flowImplctrl_2__ref_closure.add")
	return a.base + n
}

func ctxStoreSCRefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:2574:6 ctxStoreSCRefClosure")
	*ctxP = ctxV
}

func ctrl_2__ref_closure() {rt.P("fixture.go:2578:6 ctrl_2__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2584:13 func-lit")
		var s flowAdderctrl_2__ref_closure = flowImplctrl_2__ref_closure{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxClIn()
}

type flowAdderctrl_2__closure_ref interface{ add(n string) string }

type flowImplctrl_2__closure_ref struct{ base string }

func (a flowImplctrl_2__closure_ref) add(n string) string {rt.P("fixture.go:2599:38 flowImplctrl_2__closure_ref.add")
	return a.base + n
}

func ctxStoreSCClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2603:6 ctxStoreSCClosureRefIn")
	*ctxPIn = ctxVIn
}

func ctrl_2__closure_ref() {rt.P("fixture.go:2607:6 ctrl_2__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2609:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSCClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		var s flowAdderctrl_2__closure_ref = flowImplctrl_2__closure_ref{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAdderctrl_2__ref_iface interface{ add(n string) string }

type flowImplctrl_2__ref_iface struct{ base string }

func (a flowImplctrl_2__ref_iface) add(n string) string {rt.P("fixture.go:2628:36 flowImplctrl_2__ref_iface.add")
	return a.base + n
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2636:28 ctxImplSCRefIfaceIn.Run")
	var s flowAdderctrl_2__ref_iface = flowImplctrl_2__ref_iface{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctxStoreSCRefIface(ctxP *string, ctxV string) {rt.P("fixture.go:2645:6 ctxStoreSCRefIface")
	*ctxP = ctxV
}

func ctrl_2__ref_iface() {rt.P("fixture.go:2649:6 ctrl_2__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSCRefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCRefIfaceIn = ctxImplSCRefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

type flowAdderctrl_2__iface_ref interface{ add(n string) string }

type flowImplctrl_2__iface_ref struct{ base string }

func (a flowImplctrl_2__iface_ref) add(n string) string {rt.P("fixture.go:2663:36 flowImplctrl_2__iface_ref.add")
	return a.base + n
}

func ctxStoreSCIfaceRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:2667:6 ctxStoreSCIfaceRefIn")
	*ctxPIn = ctxVIn
}

type ctxRunnerSCIfaceRef interface{ Run(src string) }

type ctxImplSCIfaceRef struct{}

func (ctxImplSCIfaceRef) Run(ctxArg string) {rt.P("fixture.go:2675:26 ctxImplSCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn string
	ctxStoreSCIfaceRefIn(&ctxSlotIn, ctxSIn)
	ctxSrc := ctxSlotIn
	var s flowAdderctrl_2__iface_ref = flowImplctrl_2__iface_ref{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:2688:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_2__closure_closure interface{ add(n string) string }

type flowImplctrl_2__closure_closure struct{ base string }

func (a flowImplctrl_2__closure_closure) add(n string) string {rt.P("fixture.go:2698:42 flowImplctrl_2__closure_closure.add")
	return a.base + n
}

func ctrl_2__closure_closure() {rt.P("fixture.go:2702:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2704:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2706:14 func-lit")
			var s flowAdderctrl_2__closure_closure = flowImplctrl_2__closure_closure{base: "c10"}
			n := "c20"
			u := ctxSrc
			_ = u
			r := s.add(n)
			sinkString(r)
		}
		ctxClIn()
	}
	ctxCl()
}

type flowAdderctrl_2__iface_iface interface{ add(n string) string }

type flowImplctrl_2__iface_iface struct{ base string }

func (a flowImplctrl_2__iface_iface) add(n string) string {rt.P("fixture.go:2723:38 flowImplctrl_2__iface_iface.add")
	return a.base + n
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2731:30 ctxImplSCIfaceIfaceIn.Run")
	var s flowAdderctrl_2__iface_iface = flowImplctrl_2__iface_iface{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

type ctxRunnerSCIfaceIface interface{ Run(src string) }

type ctxImplSCIfaceIface struct{}

func (ctxImplSCIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2744:28 ctxImplSCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSCIfaceIfaceIn = ctxImplSCIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func ctrl_2__iface_iface() {rt.P("fixture.go:2750:6 ctrl_2__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceIface = ctxImplSCIfaceIface{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_2__generic_generic interface{ add(n string) string }

type flowImplctrl_2__generic_generic struct{ base string }

func (a flowImplctrl_2__generic_generic) add(n string) string {rt.P("fixture.go:2760:42 flowImplctrl_2__generic_generic.add")
	return a.base + n
}

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2764:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	var s flowAdderctrl_2__generic_generic = flowImplctrl_2__generic_generic{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__generic_generic() {rt.P("fixture.go:2774:6 ctrl_2__generic_generic")
	ctxS := sourceString()
	ctxGenSCGenericGeneric(ctxS)
}

func ctxGenSCGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2779:6 ctxGenSCGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSCGenericGenericIn(ctxSIn)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver__call_generic": flow_iface_receiver__call_generic,
	"flow_iface_receiver__call_iface": flow_iface_receiver__call_iface,
	"flow_iface_receiver__call_closure": flow_iface_receiver__call_closure,
	"flow_iface_receiver__generic_call": flow_iface_receiver__generic_call,
	"flow_iface_receiver__generic_iface": flow_iface_receiver__generic_iface,
	"flow_iface_receiver__generic_closure": flow_iface_receiver__generic_closure,
	"flow_iface_receiver__iface_call": flow_iface_receiver__iface_call,
	"flow_iface_receiver__iface_generic": flow_iface_receiver__iface_generic,
	"flow_iface_receiver__iface_closure": flow_iface_receiver__iface_closure,
	"flow_iface_receiver__closure_call": flow_iface_receiver__closure_call,
	"flow_iface_receiver__closure_generic": flow_iface_receiver__closure_generic,
	"flow_iface_receiver__closure_iface": flow_iface_receiver__closure_iface,
	"flow_iface_receiver__field_closure": flow_iface_receiver__field_closure,
	"flow_iface_receiver__closure_field": flow_iface_receiver__closure_field,
	"flow_iface_receiver__field_iface": flow_iface_receiver__field_iface,
	"flow_iface_receiver__iface_field": flow_iface_receiver__iface_field,
	"flow_iface_receiver__ref_closure": flow_iface_receiver__ref_closure,
	"flow_iface_receiver__closure_ref": flow_iface_receiver__closure_ref,
	"flow_iface_receiver__ref_iface": flow_iface_receiver__ref_iface,
	"flow_iface_receiver__iface_ref": flow_iface_receiver__iface_ref,
	"flow_iface_receiver__closure_closure": flow_iface_receiver__closure_closure,
	"flow_iface_receiver__iface_iface": flow_iface_receiver__iface_iface,
	"flow_iface_receiver__generic_generic": flow_iface_receiver__generic_generic,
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
	"flow_iface_receiver_string__call_generic": flow_iface_receiver_string__call_generic,
	"flow_iface_receiver_string__call_iface": flow_iface_receiver_string__call_iface,
	"flow_iface_receiver_string__call_closure": flow_iface_receiver_string__call_closure,
	"flow_iface_receiver_string__generic_call": flow_iface_receiver_string__generic_call,
	"flow_iface_receiver_string__generic_iface": flow_iface_receiver_string__generic_iface,
	"flow_iface_receiver_string__generic_closure": flow_iface_receiver_string__generic_closure,
	"flow_iface_receiver_string__iface_call": flow_iface_receiver_string__iface_call,
	"flow_iface_receiver_string__iface_generic": flow_iface_receiver_string__iface_generic,
	"flow_iface_receiver_string__iface_closure": flow_iface_receiver_string__iface_closure,
	"flow_iface_receiver_string__closure_call": flow_iface_receiver_string__closure_call,
	"flow_iface_receiver_string__closure_generic": flow_iface_receiver_string__closure_generic,
	"flow_iface_receiver_string__closure_iface": flow_iface_receiver_string__closure_iface,
	"flow_iface_receiver_string__field_closure": flow_iface_receiver_string__field_closure,
	"flow_iface_receiver_string__closure_field": flow_iface_receiver_string__closure_field,
	"flow_iface_receiver_string__field_iface": flow_iface_receiver_string__field_iface,
	"flow_iface_receiver_string__iface_field": flow_iface_receiver_string__iface_field,
	"flow_iface_receiver_string__ref_closure": flow_iface_receiver_string__ref_closure,
	"flow_iface_receiver_string__closure_ref": flow_iface_receiver_string__closure_ref,
	"flow_iface_receiver_string__ref_iface": flow_iface_receiver_string__ref_iface,
	"flow_iface_receiver_string__iface_ref": flow_iface_receiver_string__iface_ref,
	"flow_iface_receiver_string__closure_closure": flow_iface_receiver_string__closure_closure,
	"flow_iface_receiver_string__iface_iface": flow_iface_receiver_string__iface_iface,
	"flow_iface_receiver_string__generic_generic": flow_iface_receiver_string__generic_generic,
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
