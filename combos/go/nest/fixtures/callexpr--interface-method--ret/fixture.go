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

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:21:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__call_generic = flowImplflow_iface_receiver__call_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func ctxCallECallGeneric(ctxArg int) int {rt.P("fixture.go:31:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenECallGenericIn(ctxSIn)
	return ctxRIn
}

func flow_iface_receiver__call_generic() {rt.P("fixture.go:37:6 flow_iface_receiver__call_generic")
	ctxS := source()
	ctxR := ctxCallECallGeneric(ctxS)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__call_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__call_iface struct{ base int }

func (a flowImplflow_iface_receiver__call_iface) add(n int) int {rt.P("fixture.go:47:50 flowImplflow_iface_receiver__call_iface.add")
	return a.base + n
}

type ctxRunnerECallIfaceIn interface{ Run(src int) int }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:55:28 ctxImplECallIfaceIn.Run")
	var s flowAdderflow_iface_receiver__call_iface = flowImplflow_iface_receiver__call_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func ctxCallECallIface(ctxArg int) int {rt.P("fixture.go:64:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_iface_receiver__call_iface() {rt.P("fixture.go:71:6 flow_iface_receiver__call_iface")
	ctxS := source()
	ctxR := ctxCallECallIface(ctxS)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__call_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__call_closure struct{ base int }

func (a flowImplflow_iface_receiver__call_closure) add(n int) int {rt.P("fixture.go:81:52 flowImplflow_iface_receiver__call_closure.add")
	return a.base + n
}

func ctxCallECallClosure(ctxArg int) int {rt.P("fixture.go:85:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:87:13 func-lit")
		var s flowAdderflow_iface_receiver__call_closure = flowImplflow_iface_receiver__call_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_iface_receiver__call_closure() {rt.P("fixture.go:99:6 flow_iface_receiver__call_closure")
	ctxS := source()
	ctxR := ctxCallECallClosure(ctxS)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__generic_call interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_call struct{ base int }

func (a flowImplflow_iface_receiver__generic_call) add(n int) int {rt.P("fixture.go:109:52 flowImplflow_iface_receiver__generic_call.add")
	return a.base + n
}

func ctxCallEGenericCallIn(ctxSrc int) int {rt.P("fixture.go:113:6 ctxCallEGenericCallIn")
	var s flowAdderflow_iface_receiver__generic_call = flowImplflow_iface_receiver__generic_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__generic_call() {rt.P("fixture.go:122:6 flow_iface_receiver__generic_call")
	ctxS := source()
	ctxR := ctxGenEGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:128:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallEGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowAdderflow_iface_receiver__generic_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_iface struct{ base int }

func (a flowImplflow_iface_receiver__generic_iface) add(n int) int {rt.P("fixture.go:139:53 flowImplflow_iface_receiver__generic_iface.add")
	return a.base + n
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) int }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:147:31 ctxImplEGenericIfaceIn.Run")
	var s flowAdderflow_iface_receiver__generic_iface = flowImplflow_iface_receiver__generic_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__generic_iface() {rt.P("fixture.go:156:6 flow_iface_receiver__generic_iface")
	ctxS := source()
	ctxR := ctxGenEGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:162:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowAdderflow_iface_receiver__generic_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_closure struct{ base int }

func (a flowImplflow_iface_receiver__generic_closure) add(n int) int {rt.P("fixture.go:174:55 flowImplflow_iface_receiver__generic_closure.add")
	return a.base + n
}

func flow_iface_receiver__generic_closure() {rt.P("fixture.go:178:6 flow_iface_receiver__generic_closure")
	ctxS := source()
	ctxR := ctxGenEGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:184:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:187:13 func-lit")
		var s flowAdderflow_iface_receiver__generic_closure = flowImplflow_iface_receiver__generic_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowAdderflow_iface_receiver__iface_call interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_call struct{ base int }

func (a flowImplflow_iface_receiver__iface_call) add(n int) int {rt.P("fixture.go:203:50 flowImplflow_iface_receiver__iface_call.add")
	return a.base + n
}

func ctxCallEIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:207:6 ctxCallEIfaceCallIn")
	var s flowAdderflow_iface_receiver__iface_call = flowImplflow_iface_receiver__iface_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

type ctxRunnerEIfaceCall interface{ Run(src int) int }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:220:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallEIfaceCallIn(ctxSIn)
	return ctxRIn
}

func flow_iface_receiver__iface_call() {rt.P("fixture.go:226:6 flow_iface_receiver__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__iface_generic interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_generic struct{ base int }

func (a flowImplflow_iface_receiver__iface_generic) add(n int) int {rt.P("fixture.go:237:53 flowImplflow_iface_receiver__iface_generic.add")
	return a.base + n
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:241:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__iface_generic = flowImplflow_iface_receiver__iface_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) int }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:255:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenEIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func flow_iface_receiver__iface_generic() {rt.P("fixture.go:261:6 flow_iface_receiver__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__iface_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_closure struct{ base int }

func (a flowImplflow_iface_receiver__iface_closure) add(n int) int {rt.P("fixture.go:272:53 flowImplflow_iface_receiver__iface_closure.add")
	return a.base + n
}

type ctxRunnerEIfaceClosure interface{ Run(src int) int }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:280:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:282:13 func-lit")
		var s flowAdderflow_iface_receiver__iface_closure = flowImplflow_iface_receiver__iface_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func flow_iface_receiver__iface_closure() {rt.P("fixture.go:294:6 flow_iface_receiver__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__closure_call interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_call struct{ base int }

func (a flowImplflow_iface_receiver__closure_call) add(n int) int {rt.P("fixture.go:305:52 flowImplflow_iface_receiver__closure_call.add")
	return a.base + n
}

func ctxCallEClosureCallIn(ctxSrc int) int {rt.P("fixture.go:309:6 ctxCallEClosureCallIn")
	var s flowAdderflow_iface_receiver__closure_call = flowImplflow_iface_receiver__closure_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__closure_call() {rt.P("fixture.go:318:6 flow_iface_receiver__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:320:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallEClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderflow_iface_receiver__closure_generic interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_generic struct{ base int }

func (a flowImplflow_iface_receiver__closure_generic) add(n int) int {rt.P("fixture.go:333:55 flowImplflow_iface_receiver__closure_generic.add")
	return a.base + n
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:337:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__closure_generic = flowImplflow_iface_receiver__closure_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__closure_generic() {rt.P("fixture.go:347:6 flow_iface_receiver__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:349:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenEClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderflow_iface_receiver__closure_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_iface struct{ base int }

func (a flowImplflow_iface_receiver__closure_iface) add(n int) int {rt.P("fixture.go:362:53 flowImplflow_iface_receiver__closure_iface.add")
	return a.base + n
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) int }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:370:31 ctxImplEClosureIfaceIn.Run")
	var s flowAdderflow_iface_receiver__closure_iface = flowImplflow_iface_receiver__closure_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__closure_iface() {rt.P("fixture.go:379:6 flow_iface_receiver__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:381:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderflow_iface_receiver__field_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__field_closure struct{ base int }

func (a flowImplflow_iface_receiver__field_closure) add(n int) int {rt.P("fixture.go:395:53 flowImplflow_iface_receiver__field_closure.add")
	return a.base + n
}

type ctxBoxEFieldClosure struct{ f int }

func (ctxB *ctxBoxEFieldClosure) Run(ctxArg int) {rt.P("fixture.go:401:34 ctxBoxEFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:403:13 func-lit")
		var s flowAdderflow_iface_receiver__field_closure = flowImplflow_iface_receiver__field_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func flow_iface_receiver__field_closure() {rt.P("fixture.go:415:6 flow_iface_receiver__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderflow_iface_receiver__closure_field interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_field struct{ base int }

func (a flowImplflow_iface_receiver__closure_field) add(n int) int {rt.P("fixture.go:427:53 flowImplflow_iface_receiver__closure_field.add")
	return a.base + n
}

type ctxBoxEClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxEClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:433:38 ctxBoxEClosureFieldIn.Run")
	var s flowAdderflow_iface_receiver__closure_field = flowImplflow_iface_receiver__closure_field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	ctxBIn.f = r
}

func flow_iface_receiver__closure_field() {rt.P("fixture.go:442:6 flow_iface_receiver__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:444:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderflow_iface_receiver__field_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__field_iface struct{ base int }

func (a flowImplflow_iface_receiver__field_iface) add(n int) int {rt.P("fixture.go:459:51 flowImplflow_iface_receiver__field_iface.add")
	return a.base + n
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) int }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:467:29 ctxImplEFieldIfaceIn.Run")
	var s flowAdderflow_iface_receiver__field_iface = flowImplflow_iface_receiver__field_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

type ctxBoxEFieldIface struct{ f int }

func (ctxB *ctxBoxEFieldIface) Run(ctxArg int) {rt.P("fixture.go:478:32 ctxBoxEFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func flow_iface_receiver__field_iface() {rt.P("fixture.go:485:6 flow_iface_receiver__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderflow_iface_receiver__iface_field interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_field struct{ base int }

func (a flowImplflow_iface_receiver__iface_field) add(n int) int {rt.P("fixture.go:497:51 flowImplflow_iface_receiver__iface_field.add")
	return a.base + n
}

type ctxBoxEIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxEIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:503:36 ctxBoxEIfaceFieldIn.Run")
	var s flowAdderflow_iface_receiver__iface_field = flowImplflow_iface_receiver__iface_field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	ctxBIn.f = r
}

type ctxRunnerEIfaceField interface{ Run(src int) int }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) int {rt.P("fixture.go:516:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func flow_iface_receiver__iface_field() {rt.P("fixture.go:524:6 flow_iface_receiver__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__ref_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__ref_closure struct{ base int }

func (a flowImplflow_iface_receiver__ref_closure) add(n int) int {rt.P("fixture.go:535:51 flowImplflow_iface_receiver__ref_closure.add")
	return a.base + n
}

func ctxOutERefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:539:6 ctxOutERefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:541:13 func-lit")
		var s flowAdderflow_iface_receiver__ref_closure = flowImplflow_iface_receiver__ref_closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func flow_iface_receiver__ref_closure() {rt.P("fixture.go:553:6 flow_iface_receiver__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutERefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAdderflow_iface_receiver__closure_ref interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_ref struct{ base int }

func (a flowImplflow_iface_receiver__closure_ref) add(n int) int {rt.P("fixture.go:565:51 flowImplflow_iface_receiver__closure_ref.add")
	return a.base + n
}

func ctxOutEClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:569:6 ctxOutEClosureRefIn")
	var s flowAdderflow_iface_receiver__closure_ref = flowImplflow_iface_receiver__closure_ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	*ctxOIn = r
}

func flow_iface_receiver__closure_ref() {rt.P("fixture.go:578:6 flow_iface_receiver__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:580:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutEClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderflow_iface_receiver__ref_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__ref_iface struct{ base int }

func (a flowImplflow_iface_receiver__ref_iface) add(n int) int {rt.P("fixture.go:595:49 flowImplflow_iface_receiver__ref_iface.add")
	return a.base + n
}

type ctxRunnerERefIfaceIn interface{ Run(src int) int }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:603:27 ctxImplERefIfaceIn.Run")
	var s flowAdderflow_iface_receiver__ref_iface = flowImplflow_iface_receiver__ref_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func ctxOutERefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:612:6 ctxOutERefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func flow_iface_receiver__ref_iface() {rt.P("fixture.go:619:6 flow_iface_receiver__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutERefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAdderflow_iface_receiver__iface_ref interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_ref struct{ base int }

func (a flowImplflow_iface_receiver__iface_ref) add(n int) int {rt.P("fixture.go:631:49 flowImplflow_iface_receiver__iface_ref.add")
	return a.base + n
}

func ctxOutEIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:635:6 ctxOutEIfaceRefIn")
	var s flowAdderflow_iface_receiver__iface_ref = flowImplflow_iface_receiver__iface_ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	*ctxOIn = r
}

type ctxRunnerEIfaceRef interface{ Run(src int) int }

type ctxImplEIfaceRef struct{}

func (ctxImplEIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:648:25 ctxImplEIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutEIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func flow_iface_receiver__iface_ref() {rt.P("fixture.go:656:6 flow_iface_receiver__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__closure_closure interface{ add(n int) int }

type flowImplflow_iface_receiver__closure_closure struct{ base int }

func (a flowImplflow_iface_receiver__closure_closure) add(n int) int {rt.P("fixture.go:667:55 flowImplflow_iface_receiver__closure_closure.add")
	return a.base + n
}

func flow_iface_receiver__closure_closure() {rt.P("fixture.go:671:6 flow_iface_receiver__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:673:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:675:14 func-lit")
			var s flowAdderflow_iface_receiver__closure_closure = flowImplflow_iface_receiver__closure_closure{base: ctxSrc}
			n := 20
			u := 30
			_ = u
			r := s.add(n)
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderflow_iface_receiver__iface_iface interface{ add(n int) int }

type flowImplflow_iface_receiver__iface_iface struct{ base int }

func (a flowImplflow_iface_receiver__iface_iface) add(n int) int {rt.P("fixture.go:694:51 flowImplflow_iface_receiver__iface_iface.add")
	return a.base + n
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) int }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:702:29 ctxImplEIfaceIfaceIn.Run")
	var s flowAdderflow_iface_receiver__iface_iface = flowImplflow_iface_receiver__iface_iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

type ctxRunnerEIfaceIface interface{ Run(src int) int }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:715:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func flow_iface_receiver__iface_iface() {rt.P("fixture.go:722:6 flow_iface_receiver__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__generic_generic interface{ add(n int) int }

type flowImplflow_iface_receiver__generic_generic struct{ base int }

func (a flowImplflow_iface_receiver__generic_generic) add(n int) int {rt.P("fixture.go:733:55 flowImplflow_iface_receiver__generic_generic.add")
	return a.base + n
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:737:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderflow_iface_receiver__generic_generic = flowImplflow_iface_receiver__generic_generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__generic_generic() {rt.P("fixture.go:747:6 flow_iface_receiver__generic_generic")
	ctxS := source()
	ctxR := ctxGenEGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:753:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenEGenericGenericIn(ctxSIn)
	return ctxRIn
}

type flowAdderctrl_1__call_generic interface{ add(n int) int }

type flowImplctrl_1__call_generic struct{ base int }

func (a flowImplctrl_1__call_generic) add(n int) int {rt.P("fixture.go:764:39 flowImplctrl_1__call_generic.add")
	return a.base + n
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:768:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__call_generic = flowImplctrl_1__call_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctxCallCCallGeneric(ctxArg int) int {rt.P("fixture.go:778:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCCallGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__call_generic() {rt.P("fixture.go:784:6 ctrl_1__call_generic")
	ctxS := source()
	ctxR := ctxCallCCallGeneric(ctxS)
	sink(ctxR)
}

type flowAdderctrl_1__call_iface interface{ add(n int) int }

type flowImplctrl_1__call_iface struct{ base int }

func (a flowImplctrl_1__call_iface) add(n int) int {rt.P("fixture.go:794:37 flowImplctrl_1__call_iface.add")
	return a.base + n
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) int }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:802:28 ctxImplCCallIfaceIn.Run")
	var s flowAdderctrl_1__call_iface = flowImplctrl_1__call_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctxCallCCallIface(ctxArg int) int {rt.P("fixture.go:811:6 ctxCallCCallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCCallIfaceIn = ctxImplCCallIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__call_iface() {rt.P("fixture.go:818:6 ctrl_1__call_iface")
	ctxS := source()
	ctxR := ctxCallCCallIface(ctxS)
	sink(ctxR)
}

type flowAdderctrl_1__call_closure interface{ add(n int) int }

type flowImplctrl_1__call_closure struct{ base int }

func (a flowImplctrl_1__call_closure) add(n int) int {rt.P("fixture.go:828:39 flowImplctrl_1__call_closure.add")
	return a.base + n
}

func ctxCallCCallClosure(ctxArg int) int {rt.P("fixture.go:832:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:834:13 func-lit")
		var s flowAdderctrl_1__call_closure = flowImplctrl_1__call_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__call_closure() {rt.P("fixture.go:846:6 ctrl_1__call_closure")
	ctxS := source()
	ctxR := ctxCallCCallClosure(ctxS)
	sink(ctxR)
}

type flowAdderctrl_1__generic_call interface{ add(n int) int }

type flowImplctrl_1__generic_call struct{ base int }

func (a flowImplctrl_1__generic_call) add(n int) int {rt.P("fixture.go:856:39 flowImplctrl_1__generic_call.add")
	return a.base + n
}

func ctxCallCGenericCallIn(ctxSrc int) int {rt.P("fixture.go:860:6 ctxCallCGenericCallIn")
	var s flowAdderctrl_1__generic_call = flowImplctrl_1__generic_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__generic_call() {rt.P("fixture.go:869:6 ctrl_1__generic_call")
	ctxS := source()
	ctxR := ctxGenCGenericCall(ctxS)
	sink(ctxR)
}

func ctxGenCGenericCall[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:875:6 ctxGenCGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxCallCGenericCallIn(ctxSIn)
	return ctxRIn
}

type flowAdderctrl_1__generic_iface interface{ add(n int) int }

type flowImplctrl_1__generic_iface struct{ base int }

func (a flowImplctrl_1__generic_iface) add(n int) int {rt.P("fixture.go:886:40 flowImplctrl_1__generic_iface.add")
	return a.base + n
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) int }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:894:31 ctxImplCGenericIfaceIn.Run")
	var s flowAdderctrl_1__generic_iface = flowImplctrl_1__generic_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__generic_iface() {rt.P("fixture.go:903:6 ctrl_1__generic_iface")
	ctxS := source()
	ctxR := ctxGenCGenericIface(ctxS)
	sink(ctxR)
}

func ctxGenCGenericIface[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:909:6 ctxGenCGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCGenericIfaceIn = ctxImplCGenericIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

type flowAdderctrl_1__generic_closure interface{ add(n int) int }

type flowImplctrl_1__generic_closure struct{ base int }

func (a flowImplctrl_1__generic_closure) add(n int) int {rt.P("fixture.go:921:42 flowImplctrl_1__generic_closure.add")
	return a.base + n
}

func ctrl_1__generic_closure() {rt.P("fixture.go:925:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxR := ctxGenCGenericClosure(ctxS)
	sink(ctxR)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:931:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:934:13 func-lit")
		var s flowAdderctrl_1__generic_closure = flowImplctrl_1__generic_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

type flowAdderctrl_1__iface_call interface{ add(n int) int }

type flowImplctrl_1__iface_call struct{ base int }

func (a flowImplctrl_1__iface_call) add(n int) int {rt.P("fixture.go:950:37 flowImplctrl_1__iface_call.add")
	return a.base + n
}

func ctxCallCIfaceCallIn(ctxSrc int) int {rt.P("fixture.go:954:6 ctxCallCIfaceCallIn")
	var s flowAdderctrl_1__iface_call = flowImplctrl_1__iface_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

type ctxRunnerCIfaceCall interface{ Run(src int) int }

type ctxImplCIfaceCall struct{}

func (ctxImplCIfaceCall) Run(ctxArg int) int {rt.P("fixture.go:967:26 ctxImplCIfaceCall.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxCallCIfaceCallIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_call() {rt.P("fixture.go:973:6 ctrl_1__iface_call")
	ctxS := source()
	var ctxR ctxRunnerCIfaceCall = ctxImplCIfaceCall{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__iface_generic interface{ add(n int) int }

type flowImplctrl_1__iface_generic struct{ base int }

func (a flowImplctrl_1__iface_generic) add(n int) int {rt.P("fixture.go:984:40 flowImplctrl_1__iface_generic.add")
	return a.base + n
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:988:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__iface_generic = flowImplctrl_1__iface_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

type ctxRunnerCIfaceGeneric interface{ Run(src int) int }

type ctxImplCIfaceGeneric struct{}

func (ctxImplCIfaceGeneric) Run(ctxArg int) int {rt.P("fixture.go:1002:29 ctxImplCIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxRIn := ctxGenCIfaceGenericIn(ctxSIn)
	return ctxRIn
}

func ctrl_1__iface_generic() {rt.P("fixture.go:1008:6 ctrl_1__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerCIfaceGeneric = ctxImplCIfaceGeneric{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__iface_closure interface{ add(n int) int }

type flowImplctrl_1__iface_closure struct{ base int }

func (a flowImplctrl_1__iface_closure) add(n int) int {rt.P("fixture.go:1019:40 flowImplctrl_1__iface_closure.add")
	return a.base + n
}

type ctxRunnerCIfaceClosure interface{ Run(src int) int }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) int {rt.P("fixture.go:1027:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1029:13 func-lit")
		var s flowAdderctrl_1__iface_closure = flowImplctrl_1__iface_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func ctrl_1__iface_closure() {rt.P("fixture.go:1041:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__closure_call interface{ add(n int) int }

type flowImplctrl_1__closure_call struct{ base int }

func (a flowImplctrl_1__closure_call) add(n int) int {rt.P("fixture.go:1052:39 flowImplctrl_1__closure_call.add")
	return a.base + n
}

func ctxCallCClosureCallIn(ctxSrc int) int {rt.P("fixture.go:1056:6 ctxCallCClosureCallIn")
	var s flowAdderctrl_1__closure_call = flowImplctrl_1__closure_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__closure_call() {rt.P("fixture.go:1065:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1067:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxCallCClosureCallIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderctrl_1__closure_generic interface{ add(n int) int }

type flowImplctrl_1__closure_generic struct{ base int }

func (a flowImplctrl_1__closure_generic) add(n int) int {rt.P("fixture.go:1080:42 flowImplctrl_1__closure_generic.add")
	return a.base + n
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1084:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__closure_generic = flowImplctrl_1__closure_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__closure_generic() {rt.P("fixture.go:1094:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1096:11 func-lit")
		ctxSIn := ctxArg
		ctxRIn := ctxGenCClosureGenericIn(ctxSIn)
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderctrl_1__closure_iface interface{ add(n int) int }

type flowImplctrl_1__closure_iface struct{ base int }

func (a flowImplctrl_1__closure_iface) add(n int) int {rt.P("fixture.go:1109:40 flowImplctrl_1__closure_iface.add")
	return a.base + n
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) int }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1117:31 ctxImplCClosureIfaceIn.Run")
	var s flowAdderctrl_1__closure_iface = flowImplctrl_1__closure_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__closure_iface() {rt.P("fixture.go:1126:6 ctrl_1__closure_iface")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1128:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerCClosureIfaceIn = ctxImplCClosureIfaceIn{}
		ctxVIn := ctxRIn.Run(ctxSIn)
		return ctxVIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderctrl_1__field_closure interface{ add(n int) int }

type flowImplctrl_1__field_closure struct{ base int }

func (a flowImplctrl_1__field_closure) add(n int) int {rt.P("fixture.go:1142:40 flowImplctrl_1__field_closure.add")
	return a.base + n
}

type ctxBoxCFieldClosure struct{ f int }

func (ctxB *ctxBoxCFieldClosure) Run(ctxArg int) {rt.P("fixture.go:1148:34 ctxBoxCFieldClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1150:13 func-lit")
		var s flowAdderctrl_1__field_closure = flowImplctrl_1__field_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	ctxB.f = ctxRIn
}

func ctrl_1__field_closure() {rt.P("fixture.go:1162:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderctrl_1__closure_field interface{ add(n int) int }

type flowImplctrl_1__closure_field struct{ base int }

func (a flowImplctrl_1__closure_field) add(n int) int {rt.P("fixture.go:1174:40 flowImplctrl_1__closure_field.add")
	return a.base + n
}

type ctxBoxCClosureFieldIn struct{ f int }

func (ctxBIn *ctxBoxCClosureFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1180:38 ctxBoxCClosureFieldIn.Run")
	var s flowAdderctrl_1__closure_field = flowImplctrl_1__closure_field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	ctxBIn.f = r
}

func ctrl_1__closure_field() {rt.P("fixture.go:1189:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1191:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.Run(ctxSIn)
		ctxRIn := ctxBIn.f
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderctrl_1__field_iface interface{ add(n int) int }

type flowImplctrl_1__field_iface struct{ base int }

func (a flowImplctrl_1__field_iface) add(n int) int {rt.P("fixture.go:1206:38 flowImplctrl_1__field_iface.add")
	return a.base + n
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) int }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1214:29 ctxImplCFieldIfaceIn.Run")
	var s flowAdderctrl_1__field_iface = flowImplctrl_1__field_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

type ctxBoxCFieldIface struct{ f int }

func (ctxB *ctxBoxCFieldIface) Run(ctxArg int) {rt.P("fixture.go:1225:32 ctxBoxCFieldIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCFieldIfaceIn = ctxImplCFieldIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	ctxB.f = ctxVIn
}

func ctrl_1__field_iface() {rt.P("fixture.go:1232:6 ctrl_1__field_iface")
	ctxS := source()
	var ctxB ctxBoxCFieldIface
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderctrl_1__iface_field interface{ add(n int) int }

type flowImplctrl_1__iface_field struct{ base int }

func (a flowImplctrl_1__iface_field) add(n int) int {rt.P("fixture.go:1244:38 flowImplctrl_1__iface_field.add")
	return a.base + n
}

type ctxBoxCIfaceFieldIn struct{ f int }

func (ctxBIn *ctxBoxCIfaceFieldIn) Run(ctxSrc int) {rt.P("fixture.go:1250:36 ctxBoxCIfaceFieldIn.Run")
	var s flowAdderctrl_1__iface_field = flowImplctrl_1__iface_field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	ctxBIn.f = r
}

type ctxRunnerCIfaceField interface{ Run(src int) int }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) int {rt.P("fixture.go:1263:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.Run(ctxSIn)
	ctxRIn := ctxBIn.f
	return ctxRIn
}

func ctrl_1__iface_field() {rt.P("fixture.go:1271:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__ref_closure interface{ add(n int) int }

type flowImplctrl_1__ref_closure struct{ base int }

func (a flowImplctrl_1__ref_closure) add(n int) int {rt.P("fixture.go:1282:38 flowImplctrl_1__ref_closure.add")
	return a.base + n
}

func ctxOutCRefClosure(ctxArg int, ctxO *int) {rt.P("fixture.go:1286:6 ctxOutCRefClosure")
	ctxSrc := ctxArg
	ctxClIn := func() int {rt.P("fixture.go:1288:13 func-lit")
		var s flowAdderctrl_1__ref_closure = flowImplctrl_1__ref_closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		return r
	}
	ctxRIn := ctxClIn()
	*ctxO = ctxRIn
}

func ctrl_1__ref_closure() {rt.P("fixture.go:1300:6 ctrl_1__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefClosure(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAdderctrl_1__closure_ref interface{ add(n int) int }

type flowImplctrl_1__closure_ref struct{ base int }

func (a flowImplctrl_1__closure_ref) add(n int) int {rt.P("fixture.go:1312:38 flowImplctrl_1__closure_ref.add")
	return a.base + n
}

func ctxOutCClosureRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1316:6 ctxOutCClosureRefIn")
	var s flowAdderctrl_1__closure_ref = flowImplctrl_1__closure_ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	*ctxOIn = r
}

func ctrl_1__closure_ref() {rt.P("fixture.go:1325:6 ctrl_1__closure_ref")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1327:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxOutCClosureRefIn(ctxSIn, &ctxSlotIn)
		ctxRIn := ctxSlotIn
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderctrl_1__ref_iface interface{ add(n int) int }

type flowImplctrl_1__ref_iface struct{ base int }

func (a flowImplctrl_1__ref_iface) add(n int) int {rt.P("fixture.go:1342:36 flowImplctrl_1__ref_iface.add")
	return a.base + n
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) int }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1350:27 ctxImplCRefIfaceIn.Run")
	var s flowAdderctrl_1__ref_iface = flowImplctrl_1__ref_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctxOutCRefIface(ctxArg int, ctxO *int) {rt.P("fixture.go:1359:6 ctxOutCRefIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCRefIfaceIn = ctxImplCRefIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	*ctxO = ctxVIn
}

func ctrl_1__ref_iface() {rt.P("fixture.go:1366:6 ctrl_1__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxOutCRefIface(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAdderctrl_1__iface_ref interface{ add(n int) int }

type flowImplctrl_1__iface_ref struct{ base int }

func (a flowImplctrl_1__iface_ref) add(n int) int {rt.P("fixture.go:1378:36 flowImplctrl_1__iface_ref.add")
	return a.base + n
}

func ctxOutCIfaceRefIn(ctxSrc int, ctxOIn *int) {rt.P("fixture.go:1382:6 ctxOutCIfaceRefIn")
	var s flowAdderctrl_1__iface_ref = flowImplctrl_1__iface_ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	*ctxOIn = r
}

type ctxRunnerCIfaceRef interface{ Run(src int) int }

type ctxImplCIfaceRef struct{}

func (ctxImplCIfaceRef) Run(ctxArg int) int {rt.P("fixture.go:1395:25 ctxImplCIfaceRef.Run")
	ctxSIn := ctxArg
	var ctxSlotIn int
	ctxOutCIfaceRefIn(ctxSIn, &ctxSlotIn)
	ctxRIn := ctxSlotIn
	return ctxRIn
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1403:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__closure_closure interface{ add(n int) int }

type flowImplctrl_1__closure_closure struct{ base int }

func (a flowImplctrl_1__closure_closure) add(n int) int {rt.P("fixture.go:1414:42 flowImplctrl_1__closure_closure.add")
	return a.base + n
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1418:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() int {rt.P("fixture.go:1420:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() int {rt.P("fixture.go:1422:14 func-lit")
			var s flowAdderctrl_1__closure_closure = flowImplctrl_1__closure_closure{base: 10}
			n := 20
			u := ctxSrc
			_ = u
			r := s.add(n)
			return r
		}
		ctxRIn := ctxClIn()
		return ctxRIn
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderctrl_1__iface_iface interface{ add(n int) int }

type flowImplctrl_1__iface_iface struct{ base int }

func (a flowImplctrl_1__iface_iface) add(n int) int {rt.P("fixture.go:1441:38 flowImplctrl_1__iface_iface.add")
	return a.base + n
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) int }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) int {rt.P("fixture.go:1449:29 ctxImplCIfaceIfaceIn.Run")
	var s flowAdderctrl_1__iface_iface = flowImplctrl_1__iface_iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

type ctxRunnerCIfaceIface interface{ Run(src int) int }

type ctxImplCIfaceIface struct{}

func (ctxImplCIfaceIface) Run(ctxArg int) int {rt.P("fixture.go:1462:27 ctxImplCIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerCIfaceIfaceIn = ctxImplCIfaceIfaceIn{}
	ctxVIn := ctxRIn.Run(ctxSIn)
	return ctxVIn
}

func ctrl_1__iface_iface() {rt.P("fixture.go:1469:6 ctrl_1__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerCIfaceIface = ctxImplCIfaceIface{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__generic_generic interface{ add(n int) int }

type flowImplctrl_1__generic_generic struct{ base int }

func (a flowImplctrl_1__generic_generic) add(n int) int {rt.P("fixture.go:1480:42 flowImplctrl_1__generic_generic.add")
	return a.base + n
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) int {rt.P("fixture.go:1484:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	var s flowAdderctrl_1__generic_generic = flowImplctrl_1__generic_generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__generic_generic() {rt.P("fixture.go:1494:6 ctrl_1__generic_generic")
	ctxS := source()
	ctxR := ctxGenCGenericGeneric(ctxS)
	sink(ctxR)
}

func ctxGenCGenericGeneric[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:1500:6 ctxGenCGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxRIn := ctxGenCGenericGenericIn(ctxSIn)
	return ctxRIn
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
}
