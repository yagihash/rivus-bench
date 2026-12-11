package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_call__call_generic_store(p *int, v int) {rt.P("fixture.go:13:6 flow_defer_call__call_generic_store")
	*p = v
}

func flow_defer_call__call_generic_run(p *int, v int) {rt.P("fixture.go:17:6 flow_defer_call__call_generic_run")
	defer flow_defer_call__call_generic_store(p, v)
}

func ctxGenECallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:21:6 ctxGenECallGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__call_generic_run(&x, a)
	sink(x)
}

func ctxCallECallGeneric(ctxArg int) {rt.P("fixture.go:31:6 ctxCallECallGeneric")
	ctxSIn := ctxArg
	ctxGenECallGenericIn(ctxSIn)
}

func flow_defer_call__call_generic() {rt.P("fixture.go:36:6 flow_defer_call__call_generic")
	ctxS := source()
	ctxCallECallGeneric(ctxS)
}

func flow_defer_call__call_iface_store(p *int, v int) {rt.P("fixture.go:41:6 flow_defer_call__call_iface_store")
	*p = v
}

func flow_defer_call__call_iface_run(p *int, v int) {rt.P("fixture.go:45:6 flow_defer_call__call_iface_run")
	defer flow_defer_call__call_iface_store(p, v)
}

type ctxRunnerECallIfaceIn interface{ Run(src int) }

type ctxImplECallIfaceIn struct{}

func (ctxImplECallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:53:28 ctxImplECallIfaceIn.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__call_iface_run(&x, a)
	sink(x)
}

func ctxCallECallIface(ctxArg int) {rt.P("fixture.go:62:6 ctxCallECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerECallIfaceIn = ctxImplECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call__call_iface() {rt.P("fixture.go:68:6 flow_defer_call__call_iface")
	ctxS := source()
	ctxCallECallIface(ctxS)
}

func flow_defer_call__call_closure_store(p *int, v int) {rt.P("fixture.go:73:6 flow_defer_call__call_closure_store")
	*p = v
}

func flow_defer_call__call_closure_run(p *int, v int) {rt.P("fixture.go:77:6 flow_defer_call__call_closure_run")
	defer flow_defer_call__call_closure_store(p, v)
}

func ctxCallECallClosure(ctxArg int) {rt.P("fixture.go:81:6 ctxCallECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:83:13 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__call_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func flow_defer_call__call_closure() {rt.P("fixture.go:94:6 flow_defer_call__call_closure")
	ctxS := source()
	ctxCallECallClosure(ctxS)
}

func flow_defer_call__generic_call_store(p *int, v int) {rt.P("fixture.go:99:6 flow_defer_call__generic_call_store")
	*p = v
}

func flow_defer_call__generic_call_run(p *int, v int) {rt.P("fixture.go:103:6 flow_defer_call__generic_call_run")
	defer flow_defer_call__generic_call_store(p, v)
}

func ctxCallEGenericCallIn(ctxSrc int) {rt.P("fixture.go:107:6 ctxCallEGenericCallIn")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__generic_call_run(&x, a)
	sink(x)
}

func flow_defer_call__generic_call() {rt.P("fixture.go:116:6 flow_defer_call__generic_call")
	ctxS := source()
	ctxGenEGenericCall(ctxS)
}

func ctxGenEGenericCall[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:121:6 ctxGenEGenericCall")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxCallEGenericCallIn(ctxSIn)
}

func flow_defer_call__generic_iface_store(p *int, v int) {rt.P("fixture.go:127:6 flow_defer_call__generic_iface_store")
	*p = v
}

func flow_defer_call__generic_iface_run(p *int, v int) {rt.P("fixture.go:131:6 flow_defer_call__generic_iface_run")
	defer flow_defer_call__generic_iface_store(p, v)
}

type ctxRunnerEGenericIfaceIn interface{ Run(src int) }

type ctxImplEGenericIfaceIn struct{}

func (ctxImplEGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:139:31 ctxImplEGenericIfaceIn.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__generic_iface_run(&x, a)
	sink(x)
}

func flow_defer_call__generic_iface() {rt.P("fixture.go:148:6 flow_defer_call__generic_iface")
	ctxS := source()
	ctxGenEGenericIface(ctxS)
}

func ctxGenEGenericIface[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:153:6 ctxGenEGenericIface")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEGenericIfaceIn = ctxImplEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call__generic_closure_store(p *int, v int) {rt.P("fixture.go:160:6 flow_defer_call__generic_closure_store")
	*p = v
}

func flow_defer_call__generic_closure_run(p *int, v int) {rt.P("fixture.go:164:6 flow_defer_call__generic_closure_run")
	defer flow_defer_call__generic_closure_store(p, v)
}

func flow_defer_call__generic_closure() {rt.P("fixture.go:168:6 flow_defer_call__generic_closure")
	ctxS := source()
	ctxGenEGenericClosure(ctxS)
}

func ctxGenEGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:173:6 ctxGenEGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:176:13 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__generic_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func flow_defer_call__iface_call_store(p *int, v int) {rt.P("fixture.go:187:6 flow_defer_call__iface_call_store")
	*p = v
}

func flow_defer_call__iface_call_run(p *int, v int) {rt.P("fixture.go:191:6 flow_defer_call__iface_call_run")
	defer flow_defer_call__iface_call_store(p, v)
}

func ctxCallEIfaceCallIn(ctxSrc int) {rt.P("fixture.go:195:6 ctxCallEIfaceCallIn")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_call_run(&x, a)
	sink(x)
}

type ctxRunnerEIfaceCall interface{ Run(src int) }

type ctxImplEIfaceCall struct{}

func (ctxImplEIfaceCall) Run(ctxArg int) {rt.P("fixture.go:208:26 ctxImplEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallEIfaceCallIn(ctxSIn)
}

func flow_defer_call__iface_call() {rt.P("fixture.go:213:6 flow_defer_call__iface_call")
	ctxS := source()
	var ctxR ctxRunnerEIfaceCall = ctxImplEIfaceCall{}
	ctxR.Run(ctxS)
}

func flow_defer_call__iface_generic_store(p *int, v int) {rt.P("fixture.go:219:6 flow_defer_call__iface_generic_store")
	*p = v
}

func flow_defer_call__iface_generic_run(p *int, v int) {rt.P("fixture.go:223:6 flow_defer_call__iface_generic_run")
	defer flow_defer_call__iface_generic_store(p, v)
}

func ctxGenEIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:227:6 ctxGenEIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_generic_run(&x, a)
	sink(x)
}

type ctxRunnerEIfaceGeneric interface{ Run(src int) }

type ctxImplEIfaceGeneric struct{}

func (ctxImplEIfaceGeneric) Run(ctxArg int) {rt.P("fixture.go:241:29 ctxImplEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenEIfaceGenericIn(ctxSIn)
}

func flow_defer_call__iface_generic() {rt.P("fixture.go:246:6 flow_defer_call__iface_generic")
	ctxS := source()
	var ctxR ctxRunnerEIfaceGeneric = ctxImplEIfaceGeneric{}
	ctxR.Run(ctxS)
}

func flow_defer_call__iface_closure_store(p *int, v int) {rt.P("fixture.go:252:6 flow_defer_call__iface_closure_store")
	*p = v
}

func flow_defer_call__iface_closure_run(p *int, v int) {rt.P("fixture.go:256:6 flow_defer_call__iface_closure_run")
	defer flow_defer_call__iface_closure_store(p, v)
}

type ctxRunnerEIfaceClosure interface{ Run(src int) }

type ctxImplEIfaceClosure struct{}

func (ctxImplEIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:264:29 ctxImplEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:266:13 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__iface_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func flow_defer_call__iface_closure() {rt.P("fixture.go:277:6 flow_defer_call__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerEIfaceClosure = ctxImplEIfaceClosure{}
	ctxR.Run(ctxS)
}

func flow_defer_call__closure_call_store(p *int, v int) {rt.P("fixture.go:283:6 flow_defer_call__closure_call_store")
	*p = v
}

func flow_defer_call__closure_call_run(p *int, v int) {rt.P("fixture.go:287:6 flow_defer_call__closure_call_run")
	defer flow_defer_call__closure_call_store(p, v)
}

func ctxCallEClosureCallIn(ctxSrc int) {rt.P("fixture.go:291:6 ctxCallEClosureCallIn")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__closure_call_run(&x, a)
	sink(x)
}

func flow_defer_call__closure_call() {rt.P("fixture.go:300:6 flow_defer_call__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:302:11 func-lit")
		ctxSIn := ctxArg
		ctxCallEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func flow_defer_call__closure_generic_store(p *int, v int) {rt.P("fixture.go:309:6 flow_defer_call__closure_generic_store")
	*p = v
}

func flow_defer_call__closure_generic_run(p *int, v int) {rt.P("fixture.go:313:6 flow_defer_call__closure_generic_run")
	defer flow_defer_call__closure_generic_store(p, v)
}

func ctxGenEClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:317:6 ctxGenEClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__closure_generic_run(&x, a)
	sink(x)
}

func flow_defer_call__closure_generic() {rt.P("fixture.go:327:6 flow_defer_call__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:329:11 func-lit")
		ctxSIn := ctxArg
		ctxGenEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

func flow_defer_call__closure_iface_store(p *int, v int) {rt.P("fixture.go:336:6 flow_defer_call__closure_iface_store")
	*p = v
}

func flow_defer_call__closure_iface_run(p *int, v int) {rt.P("fixture.go:340:6 flow_defer_call__closure_iface_run")
	defer flow_defer_call__closure_iface_store(p, v)
}

type ctxRunnerEClosureIfaceIn interface{ Run(src int) }

type ctxImplEClosureIfaceIn struct{}

func (ctxImplEClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:348:31 ctxImplEClosureIfaceIn.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__closure_iface_run(&x, a)
	sink(x)
}

func flow_defer_call__closure_iface() {rt.P("fixture.go:357:6 flow_defer_call__closure_iface")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:359:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerEClosureIfaceIn = ctxImplEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

func flow_defer_call__field_closure_store(p *int, v int) {rt.P("fixture.go:367:6 flow_defer_call__field_closure_store")
	*p = v
}

func flow_defer_call__field_closure_run(p *int, v int) {rt.P("fixture.go:371:6 flow_defer_call__field_closure_run")
	defer flow_defer_call__field_closure_store(p, v)
}

type ctxBoxEFieldClosure struct{ f int }

func flow_defer_call__field_closure() {rt.P("fixture.go:377:6 flow_defer_call__field_closure")
	ctxS := source()
	var ctxB ctxBoxEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:383:13 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__field_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func flow_defer_call__closure_field_store(p *int, v int) {rt.P("fixture.go:394:6 flow_defer_call__closure_field_store")
	*p = v
}

func flow_defer_call__closure_field_run(p *int, v int) {rt.P("fixture.go:398:6 flow_defer_call__closure_field_run")
	defer flow_defer_call__closure_field_store(p, v)
}

type ctxBoxEClosureFieldIn struct{ f int }

func flow_defer_call__closure_field() {rt.P("fixture.go:404:6 flow_defer_call__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:406:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__closure_field_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func flow_defer_call__field_iface_store(p *int, v int) {rt.P("fixture.go:421:6 flow_defer_call__field_iface_store")
	*p = v
}

func flow_defer_call__field_iface_run(p *int, v int) {rt.P("fixture.go:425:6 flow_defer_call__field_iface_run")
	defer flow_defer_call__field_iface_store(p, v)
}

type ctxRunnerEFieldIfaceIn interface{ Run(src int) }

type ctxImplEFieldIfaceIn struct{}

func (ctxImplEFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:433:29 ctxImplEFieldIfaceIn.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__field_iface_run(&x, a)
	sink(x)
}

type ctxBoxEFieldIface struct{ f int }

func flow_defer_call__field_iface() {rt.P("fixture.go:444:6 flow_defer_call__field_iface")
	ctxS := source()
	var ctxB ctxBoxEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEFieldIfaceIn = ctxImplEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call__iface_field_store(p *int, v int) {rt.P("fixture.go:454:6 flow_defer_call__iface_field_store")
	*p = v
}

func flow_defer_call__iface_field_run(p *int, v int) {rt.P("fixture.go:458:6 flow_defer_call__iface_field_run")
	defer flow_defer_call__iface_field_store(p, v)
}

type ctxBoxEIfaceFieldIn struct{ f int }

type ctxRunnerEIfaceField interface{ Run(src int) }

type ctxImplEIfaceField struct{}

func (ctxImplEIfaceField) Run(ctxArg int) {rt.P("fixture.go:468:27 ctxImplEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_field_run(&x, a)
	sink(x)
}

func flow_defer_call__iface_field() {rt.P("fixture.go:481:6 flow_defer_call__iface_field")
	ctxS := source()
	var ctxR ctxRunnerEIfaceField = ctxImplEIfaceField{}
	ctxR.Run(ctxS)
}

func flow_defer_call__ref_closure_store(p *int, v int) {rt.P("fixture.go:487:6 flow_defer_call__ref_closure_store")
	*p = v
}

func flow_defer_call__ref_closure_run(p *int, v int) {rt.P("fixture.go:491:6 flow_defer_call__ref_closure_run")
	defer flow_defer_call__ref_closure_store(p, v)
}

func ctxStoreERefClosure(ctxP *int, ctxV int) {rt.P("fixture.go:495:6 ctxStoreERefClosure")
	*ctxP = ctxV
}

func flow_defer_call__ref_closure() {rt.P("fixture.go:499:6 flow_defer_call__ref_closure")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:505:13 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__ref_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func flow_defer_call__closure_ref_store(p *int, v int) {rt.P("fixture.go:516:6 flow_defer_call__closure_ref_store")
	*p = v
}

func flow_defer_call__closure_ref_run(p *int, v int) {rt.P("fixture.go:520:6 flow_defer_call__closure_ref_run")
	defer flow_defer_call__closure_ref_store(p, v)
}

func ctxStoreEClosureRefIn(ctxPIn *int, ctxVIn int) {rt.P("fixture.go:524:6 ctxStoreEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_defer_call__closure_ref() {rt.P("fixture.go:528:6 flow_defer_call__closure_ref")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:530:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn int
		ctxStoreEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__closure_ref_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func flow_defer_call__ref_iface_store(p *int, v int) {rt.P("fixture.go:545:6 flow_defer_call__ref_iface_store")
	*p = v
}

func flow_defer_call__ref_iface_run(p *int, v int) {rt.P("fixture.go:549:6 flow_defer_call__ref_iface_run")
	defer flow_defer_call__ref_iface_store(p, v)
}

type ctxRunnerERefIfaceIn interface{ Run(src int) }

type ctxImplERefIfaceIn struct{}

func (ctxImplERefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:557:27 ctxImplERefIfaceIn.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__ref_iface_run(&x, a)
	sink(x)
}

func ctxStoreERefIface(ctxP *int, ctxV int) {rt.P("fixture.go:566:6 ctxStoreERefIface")
	*ctxP = ctxV
}

func flow_defer_call__ref_iface() {rt.P("fixture.go:570:6 flow_defer_call__ref_iface")
	ctxS := source()
	var ctxSlot int
	ctxStoreERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerERefIfaceIn = ctxImplERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call__iface_ref_store(p *int, v int) {rt.P("fixture.go:580:6 flow_defer_call__iface_ref_store")
	*p = v
}

func flow_defer_call__iface_ref_run(p *int, v int) {rt.P("fixture.go:584:6 flow_defer_call__iface_ref_run")
	defer flow_defer_call__iface_ref_store(p, v)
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
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_ref_run(&x, a)
	sink(x)
}

func flow_defer_call__iface_ref() {rt.P("fixture.go:609:6 flow_defer_call__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerEIfaceRef = ctxImplEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_defer_call__closure_closure_store(p *int, v int) {rt.P("fixture.go:615:6 flow_defer_call__closure_closure_store")
	*p = v
}

func flow_defer_call__closure_closure_run(p *int, v int) {rt.P("fixture.go:619:6 flow_defer_call__closure_closure_run")
	defer flow_defer_call__closure_closure_store(p, v)
}

func flow_defer_call__closure_closure() {rt.P("fixture.go:623:6 flow_defer_call__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:625:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:627:14 func-lit")
			x := 0
			a := ctxSrc
			u := 20
			_ = u
			flow_defer_call__closure_closure_run(&x, a)
			sink(x)
		}
		ctxClIn()
	}
	ctxCl()
}

func flow_defer_call__iface_iface_store(p *int, v int) {rt.P("fixture.go:640:6 flow_defer_call__iface_iface_store")
	*p = v
}

func flow_defer_call__iface_iface_run(p *int, v int) {rt.P("fixture.go:644:6 flow_defer_call__iface_iface_run")
	defer flow_defer_call__iface_iface_store(p, v)
}

type ctxRunnerEIfaceIfaceIn interface{ Run(src int) }

type ctxImplEIfaceIfaceIn struct{}

func (ctxImplEIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:652:29 ctxImplEIfaceIfaceIn.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_iface_run(&x, a)
	sink(x)
}

type ctxRunnerEIfaceIface interface{ Run(src int) }

type ctxImplEIfaceIface struct{}

func (ctxImplEIfaceIface) Run(ctxArg int) {rt.P("fixture.go:665:27 ctxImplEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerEIfaceIfaceIn = ctxImplEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call__iface_iface() {rt.P("fixture.go:671:6 flow_defer_call__iface_iface")
	ctxS := source()
	var ctxR ctxRunnerEIfaceIface = ctxImplEIfaceIface{}
	ctxR.Run(ctxS)
}

func flow_defer_call__generic_generic_store(p *int, v int) {rt.P("fixture.go:677:6 flow_defer_call__generic_generic_store")
	*p = v
}

func flow_defer_call__generic_generic_run(p *int, v int) {rt.P("fixture.go:681:6 flow_defer_call__generic_generic_run")
	defer flow_defer_call__generic_generic_store(p, v)
}

func ctxGenEGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:685:6 ctxGenEGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__generic_generic_run(&x, a)
	sink(x)
}

func flow_defer_call__generic_generic() {rt.P("fixture.go:695:6 flow_defer_call__generic_generic")
	ctxS := source()
	ctxGenEGenericGeneric(ctxS)
}

func ctxGenEGenericGeneric[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:700:6 ctxGenEGenericGeneric")
	ctxArg := int(ctxP)
	ctxSIn := ctxArg
	ctxGenEGenericGenericIn(ctxSIn)
}

func ctrl_1__call_generic_store(p *int, v int) {rt.P("fixture.go:706:6 ctrl_1__call_generic_store")
	*p = v
}

func ctrl_1__call_generic_run(p *int, v int) {rt.P("fixture.go:710:6 ctrl_1__call_generic_run")
	defer ctrl_1__call_generic_store(p, v)
}

func ctxGenCCallGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:714:6 ctxGenCCallGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_generic_run(&x, a)
	sink(x)
}

func ctxCallCCallGeneric(ctxArg int) {rt.P("fixture.go:724:6 ctxCallCCallGeneric")
	ctxSIn := ctxArg
	ctxGenCCallGenericIn(ctxSIn)
}

func ctrl_1__call_generic() {rt.P("fixture.go:729:6 ctrl_1__call_generic")
	ctxS := source()
	ctxCallCCallGeneric(ctxS)
}

func ctrl_1__call_iface_store(p *int, v int) {rt.P("fixture.go:734:6 ctrl_1__call_iface_store")
	*p = v
}

func ctrl_1__call_iface_run(p *int, v int) {rt.P("fixture.go:738:6 ctrl_1__call_iface_run")
	defer ctrl_1__call_iface_store(p, v)
}

type ctxRunnerCCallIfaceIn interface{ Run(src int) }

type ctxImplCCallIfaceIn struct{}

func (ctxImplCCallIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:746:28 ctxImplCCallIfaceIn.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_iface_run(&x, a)
	sink(x)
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

func ctrl_1__call_closure_store(p *int, v int) {rt.P("fixture.go:766:6 ctrl_1__call_closure_store")
	*p = v
}

func ctrl_1__call_closure_run(p *int, v int) {rt.P("fixture.go:770:6 ctrl_1__call_closure_run")
	defer ctrl_1__call_closure_store(p, v)
}

func ctxCallCCallClosure(ctxArg int) {rt.P("fixture.go:774:6 ctxCallCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:776:13 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__call_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func ctrl_1__call_closure() {rt.P("fixture.go:787:6 ctrl_1__call_closure")
	ctxS := source()
	ctxCallCCallClosure(ctxS)
}

func ctrl_1__generic_call_store(p *int, v int) {rt.P("fixture.go:792:6 ctrl_1__generic_call_store")
	*p = v
}

func ctrl_1__generic_call_run(p *int, v int) {rt.P("fixture.go:796:6 ctrl_1__generic_call_run")
	defer ctrl_1__generic_call_store(p, v)
}

func ctxCallCGenericCallIn(ctxSrc int) {rt.P("fixture.go:800:6 ctxCallCGenericCallIn")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_call_run(&x, a)
	sink(x)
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

func ctrl_1__generic_iface_store(p *int, v int) {rt.P("fixture.go:820:6 ctrl_1__generic_iface_store")
	*p = v
}

func ctrl_1__generic_iface_run(p *int, v int) {rt.P("fixture.go:824:6 ctrl_1__generic_iface_run")
	defer ctrl_1__generic_iface_store(p, v)
}

type ctxRunnerCGenericIfaceIn interface{ Run(src int) }

type ctxImplCGenericIfaceIn struct{}

func (ctxImplCGenericIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:832:31 ctxImplCGenericIfaceIn.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_iface_run(&x, a)
	sink(x)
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

func ctrl_1__generic_closure_store(p *int, v int) {rt.P("fixture.go:853:6 ctrl_1__generic_closure_store")
	*p = v
}

func ctrl_1__generic_closure_run(p *int, v int) {rt.P("fixture.go:857:6 ctrl_1__generic_closure_run")
	defer ctrl_1__generic_closure_store(p, v)
}

func ctrl_1__generic_closure() {rt.P("fixture.go:861:6 ctrl_1__generic_closure")
	ctxS := source()
	ctxGenCGenericClosure(ctxS)
}

func ctxGenCGenericClosure[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:866:6 ctxGenCGenericClosure")
	ctxArg := int(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:869:13 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__generic_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func ctrl_1__iface_call_store(p *int, v int) {rt.P("fixture.go:880:6 ctrl_1__iface_call_store")
	*p = v
}

func ctrl_1__iface_call_run(p *int, v int) {rt.P("fixture.go:884:6 ctrl_1__iface_call_run")
	defer ctrl_1__iface_call_store(p, v)
}

func ctxCallCIfaceCallIn(ctxSrc int) {rt.P("fixture.go:888:6 ctxCallCIfaceCallIn")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_call_run(&x, a)
	sink(x)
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

func ctrl_1__iface_generic_store(p *int, v int) {rt.P("fixture.go:912:6 ctrl_1__iface_generic_store")
	*p = v
}

func ctrl_1__iface_generic_run(p *int, v int) {rt.P("fixture.go:916:6 ctrl_1__iface_generic_run")
	defer ctrl_1__iface_generic_store(p, v)
}

func ctxGenCIfaceGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:920:6 ctxGenCIfaceGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_generic_run(&x, a)
	sink(x)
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

func ctrl_1__iface_closure_store(p *int, v int) {rt.P("fixture.go:945:6 ctrl_1__iface_closure_store")
	*p = v
}

func ctrl_1__iface_closure_run(p *int, v int) {rt.P("fixture.go:949:6 ctrl_1__iface_closure_run")
	defer ctrl_1__iface_closure_store(p, v)
}

type ctxRunnerCIfaceClosure interface{ Run(src int) }

type ctxImplCIfaceClosure struct{}

func (ctxImplCIfaceClosure) Run(ctxArg int) {rt.P("fixture.go:957:29 ctxImplCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:959:13 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__iface_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func ctrl_1__iface_closure() {rt.P("fixture.go:970:6 ctrl_1__iface_closure")
	ctxS := source()
	var ctxR ctxRunnerCIfaceClosure = ctxImplCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctrl_1__closure_call_store(p *int, v int) {rt.P("fixture.go:976:6 ctrl_1__closure_call_store")
	*p = v
}

func ctrl_1__closure_call_run(p *int, v int) {rt.P("fixture.go:980:6 ctrl_1__closure_call_run")
	defer ctrl_1__closure_call_store(p, v)
}

func ctxCallCClosureCallIn(ctxSrc int) {rt.P("fixture.go:984:6 ctxCallCClosureCallIn")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__closure_call_run(&x, a)
	sink(x)
}

func ctrl_1__closure_call() {rt.P("fixture.go:993:6 ctrl_1__closure_call")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:995:11 func-lit")
		ctxSIn := ctxArg
		ctxCallCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctrl_1__closure_generic_store(p *int, v int) {rt.P("fixture.go:1002:6 ctrl_1__closure_generic_store")
	*p = v
}

func ctrl_1__closure_generic_run(p *int, v int) {rt.P("fixture.go:1006:6 ctrl_1__closure_generic_run")
	defer ctrl_1__closure_generic_store(p, v)
}

func ctxGenCClosureGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1010:6 ctxGenCClosureGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__closure_generic_run(&x, a)
	sink(x)
}

func ctrl_1__closure_generic() {rt.P("fixture.go:1020:6 ctrl_1__closure_generic")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1022:11 func-lit")
		ctxSIn := ctxArg
		ctxGenCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

func ctrl_1__closure_iface_store(p *int, v int) {rt.P("fixture.go:1029:6 ctrl_1__closure_iface_store")
	*p = v
}

func ctrl_1__closure_iface_run(p *int, v int) {rt.P("fixture.go:1033:6 ctrl_1__closure_iface_run")
	defer ctrl_1__closure_iface_store(p, v)
}

type ctxRunnerCClosureIfaceIn interface{ Run(src int) }

type ctxImplCClosureIfaceIn struct{}

func (ctxImplCClosureIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1041:31 ctxImplCClosureIfaceIn.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__closure_iface_run(&x, a)
	sink(x)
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

func ctrl_1__field_closure_store(p *int, v int) {rt.P("fixture.go:1060:6 ctrl_1__field_closure_store")
	*p = v
}

func ctrl_1__field_closure_run(p *int, v int) {rt.P("fixture.go:1064:6 ctrl_1__field_closure_run")
	defer ctrl_1__field_closure_store(p, v)
}

type ctxBoxCFieldClosure struct{ f int }

func ctrl_1__field_closure() {rt.P("fixture.go:1070:6 ctrl_1__field_closure")
	ctxS := source()
	var ctxB ctxBoxCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1076:13 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__field_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func ctrl_1__closure_field_store(p *int, v int) {rt.P("fixture.go:1087:6 ctrl_1__closure_field_store")
	*p = v
}

func ctrl_1__closure_field_run(p *int, v int) {rt.P("fixture.go:1091:6 ctrl_1__closure_field_run")
	defer ctrl_1__closure_field_store(p, v)
}

type ctxBoxCClosureFieldIn struct{ f int }

func ctrl_1__closure_field() {rt.P("fixture.go:1097:6 ctrl_1__closure_field")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1099:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_field_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__field_iface_store(p *int, v int) {rt.P("fixture.go:1114:6 ctrl_1__field_iface_store")
	*p = v
}

func ctrl_1__field_iface_run(p *int, v int) {rt.P("fixture.go:1118:6 ctrl_1__field_iface_run")
	defer ctrl_1__field_iface_store(p, v)
}

type ctxRunnerCFieldIfaceIn interface{ Run(src int) }

type ctxImplCFieldIfaceIn struct{}

func (ctxImplCFieldIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1126:29 ctxImplCFieldIfaceIn.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_iface_run(&x, a)
	sink(x)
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

func ctrl_1__iface_field_store(p *int, v int) {rt.P("fixture.go:1147:6 ctrl_1__iface_field_store")
	*p = v
}

func ctrl_1__iface_field_run(p *int, v int) {rt.P("fixture.go:1151:6 ctrl_1__iface_field_run")
	defer ctrl_1__iface_field_store(p, v)
}

type ctxBoxCIfaceFieldIn struct{ f int }

type ctxRunnerCIfaceField interface{ Run(src int) }

type ctxImplCIfaceField struct{}

func (ctxImplCIfaceField) Run(ctxArg int) {rt.P("fixture.go:1161:27 ctxImplCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_field_run(&x, a)
	sink(x)
}

func ctrl_1__iface_field() {rt.P("fixture.go:1174:6 ctrl_1__iface_field")
	ctxS := source()
	var ctxR ctxRunnerCIfaceField = ctxImplCIfaceField{}
	ctxR.Run(ctxS)
}

func ctrl_1__ref_closure_store(p *int, v int) {rt.P("fixture.go:1180:6 ctrl_1__ref_closure_store")
	*p = v
}

func ctrl_1__ref_closure_run(p *int, v int) {rt.P("fixture.go:1184:6 ctrl_1__ref_closure_run")
	defer ctrl_1__ref_closure_store(p, v)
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
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__ref_closure_run(&x, a)
		sink(x)
	}
	ctxClIn()
}

func ctrl_1__closure_ref_store(p *int, v int) {rt.P("fixture.go:1209:6 ctrl_1__closure_ref_store")
	*p = v
}

func ctrl_1__closure_ref_run(p *int, v int) {rt.P("fixture.go:1213:6 ctrl_1__closure_ref_run")
	defer ctrl_1__closure_ref_store(p, v)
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
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_ref_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__ref_iface_store(p *int, v int) {rt.P("fixture.go:1238:6 ctrl_1__ref_iface_store")
	*p = v
}

func ctrl_1__ref_iface_run(p *int, v int) {rt.P("fixture.go:1242:6 ctrl_1__ref_iface_run")
	defer ctrl_1__ref_iface_store(p, v)
}

type ctxRunnerCRefIfaceIn interface{ Run(src int) }

type ctxImplCRefIfaceIn struct{}

func (ctxImplCRefIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1250:27 ctxImplCRefIfaceIn.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_iface_run(&x, a)
	sink(x)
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

func ctrl_1__iface_ref_store(p *int, v int) {rt.P("fixture.go:1273:6 ctrl_1__iface_ref_store")
	*p = v
}

func ctrl_1__iface_ref_run(p *int, v int) {rt.P("fixture.go:1277:6 ctrl_1__iface_ref_run")
	defer ctrl_1__iface_ref_store(p, v)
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
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_ref_run(&x, a)
	sink(x)
}

func ctrl_1__iface_ref() {rt.P("fixture.go:1302:6 ctrl_1__iface_ref")
	ctxS := source()
	var ctxR ctxRunnerCIfaceRef = ctxImplCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_1__closure_closure_store(p *int, v int) {rt.P("fixture.go:1308:6 ctrl_1__closure_closure_store")
	*p = v
}

func ctrl_1__closure_closure_run(p *int, v int) {rt.P("fixture.go:1312:6 ctrl_1__closure_closure_run")
	defer ctrl_1__closure_closure_store(p, v)
}

func ctrl_1__closure_closure() {rt.P("fixture.go:1316:6 ctrl_1__closure_closure")
	ctxArg := source()
	ctxCl := func() {rt.P("fixture.go:1318:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:1320:14 func-lit")
			x := 0
			a := 10
			u := ctxSrc
			_ = u
			ctrl_1__closure_closure_run(&x, a)
			sink(x)
		}
		ctxClIn()
	}
	ctxCl()
}

func ctrl_1__iface_iface_store(p *int, v int) {rt.P("fixture.go:1333:6 ctrl_1__iface_iface_store")
	*p = v
}

func ctrl_1__iface_iface_run(p *int, v int) {rt.P("fixture.go:1337:6 ctrl_1__iface_iface_run")
	defer ctrl_1__iface_iface_store(p, v)
}

type ctxRunnerCIfaceIfaceIn interface{ Run(src int) }

type ctxImplCIfaceIfaceIn struct{}

func (ctxImplCIfaceIfaceIn) Run(ctxSrc int) {rt.P("fixture.go:1345:29 ctxImplCIfaceIfaceIn.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_iface_run(&x, a)
	sink(x)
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

func ctrl_1__generic_generic_store(p *int, v int) {rt.P("fixture.go:1370:6 ctrl_1__generic_generic_store")
	*p = v
}

func ctrl_1__generic_generic_run(p *int, v int) {rt.P("fixture.go:1374:6 ctrl_1__generic_generic_run")
	defer ctrl_1__generic_generic_store(p, v)
}

func ctxGenCGenericGenericIn[ctxTIn ~int](ctxPIn ctxTIn) {rt.P("fixture.go:1378:6 ctxGenCGenericGenericIn")
	ctxSrc := int(ctxPIn)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_generic_run(&x, a)
	sink(x)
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

func flow_defer_call_string__call_generic_store(p *string, v string) {rt.P("fixture.go:1399:6 flow_defer_call_string__call_generic_store")
	*p = v
}

func flow_defer_call_string__call_generic_run(p *string, v string) {rt.P("fixture.go:1403:6 flow_defer_call_string__call_generic_run")
	defer flow_defer_call_string__call_generic_store(p, v)
}

func ctxGenSECallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1407:6 ctxGenSECallGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__call_generic_run(&x, a)
	sinkString(x)
}

func ctxCallSECallGeneric(ctxArg string) {rt.P("fixture.go:1417:6 ctxCallSECallGeneric")
	ctxSIn := ctxArg
	ctxGenSECallGenericIn(ctxSIn)
}

func flow_defer_call_string__call_generic() {rt.P("fixture.go:1422:6 flow_defer_call_string__call_generic")
	ctxS := sourceString()
	ctxCallSECallGeneric(ctxS)
}

func flow_defer_call_string__call_iface_store(p *string, v string) {rt.P("fixture.go:1427:6 flow_defer_call_string__call_iface_store")
	*p = v
}

func flow_defer_call_string__call_iface_run(p *string, v string) {rt.P("fixture.go:1431:6 flow_defer_call_string__call_iface_run")
	defer flow_defer_call_string__call_iface_store(p, v)
}

type ctxRunnerSECallIfaceIn interface{ Run(src string) }

type ctxImplSECallIfaceIn struct{}

func (ctxImplSECallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1439:29 ctxImplSECallIfaceIn.Run")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__call_iface_run(&x, a)
	sinkString(x)
}

func ctxCallSECallIface(ctxArg string) {rt.P("fixture.go:1448:6 ctxCallSECallIface")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSECallIfaceIn = ctxImplSECallIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call_string__call_iface() {rt.P("fixture.go:1454:6 flow_defer_call_string__call_iface")
	ctxS := sourceString()
	ctxCallSECallIface(ctxS)
}

func flow_defer_call_string__call_closure_store(p *string, v string) {rt.P("fixture.go:1459:6 flow_defer_call_string__call_closure_store")
	*p = v
}

func flow_defer_call_string__call_closure_run(p *string, v string) {rt.P("fixture.go:1463:6 flow_defer_call_string__call_closure_run")
	defer flow_defer_call_string__call_closure_store(p, v)
}

func ctxCallSECallClosure(ctxArg string) {rt.P("fixture.go:1467:6 ctxCallSECallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1469:13 func-lit")
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_defer_call_string__call_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func flow_defer_call_string__call_closure() {rt.P("fixture.go:1480:6 flow_defer_call_string__call_closure")
	ctxS := sourceString()
	ctxCallSECallClosure(ctxS)
}

func flow_defer_call_string__generic_call_store(p *string, v string) {rt.P("fixture.go:1485:6 flow_defer_call_string__generic_call_store")
	*p = v
}

func flow_defer_call_string__generic_call_run(p *string, v string) {rt.P("fixture.go:1489:6 flow_defer_call_string__generic_call_run")
	defer flow_defer_call_string__generic_call_store(p, v)
}

func ctxCallSEGenericCallIn(ctxSrc string) {rt.P("fixture.go:1493:6 ctxCallSEGenericCallIn")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__generic_call_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__generic_call() {rt.P("fixture.go:1502:6 flow_defer_call_string__generic_call")
	ctxS := sourceString()
	ctxGenSEGenericCall(ctxS)
}

func ctxGenSEGenericCall[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1507:6 ctxGenSEGenericCall")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxCallSEGenericCallIn(ctxSIn)
}

func flow_defer_call_string__generic_iface_store(p *string, v string) {rt.P("fixture.go:1513:6 flow_defer_call_string__generic_iface_store")
	*p = v
}

func flow_defer_call_string__generic_iface_run(p *string, v string) {rt.P("fixture.go:1517:6 flow_defer_call_string__generic_iface_run")
	defer flow_defer_call_string__generic_iface_store(p, v)
}

type ctxRunnerSEGenericIfaceIn interface{ Run(src string) }

type ctxImplSEGenericIfaceIn struct{}

func (ctxImplSEGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1525:32 ctxImplSEGenericIfaceIn.Run")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__generic_iface_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__generic_iface() {rt.P("fixture.go:1534:6 flow_defer_call_string__generic_iface")
	ctxS := sourceString()
	ctxGenSEGenericIface(ctxS)
}

func ctxGenSEGenericIface[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1539:6 ctxGenSEGenericIface")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEGenericIfaceIn = ctxImplSEGenericIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call_string__generic_closure_store(p *string, v string) {rt.P("fixture.go:1546:6 flow_defer_call_string__generic_closure_store")
	*p = v
}

func flow_defer_call_string__generic_closure_run(p *string, v string) {rt.P("fixture.go:1550:6 flow_defer_call_string__generic_closure_run")
	defer flow_defer_call_string__generic_closure_store(p, v)
}

func flow_defer_call_string__generic_closure() {rt.P("fixture.go:1554:6 flow_defer_call_string__generic_closure")
	ctxS := sourceString()
	ctxGenSEGenericClosure(ctxS)
}

func ctxGenSEGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:1559:6 ctxGenSEGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1562:13 func-lit")
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_defer_call_string__generic_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func flow_defer_call_string__iface_call_store(p *string, v string) {rt.P("fixture.go:1573:6 flow_defer_call_string__iface_call_store")
	*p = v
}

func flow_defer_call_string__iface_call_run(p *string, v string) {rt.P("fixture.go:1577:6 flow_defer_call_string__iface_call_run")
	defer flow_defer_call_string__iface_call_store(p, v)
}

func ctxCallSEIfaceCallIn(ctxSrc string) {rt.P("fixture.go:1581:6 ctxCallSEIfaceCallIn")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__iface_call_run(&x, a)
	sinkString(x)
}

type ctxRunnerSEIfaceCall interface{ Run(src string) }

type ctxImplSEIfaceCall struct{}

func (ctxImplSEIfaceCall) Run(ctxArg string) {rt.P("fixture.go:1594:27 ctxImplSEIfaceCall.Run")
	ctxSIn := ctxArg
	ctxCallSEIfaceCallIn(ctxSIn)
}

func flow_defer_call_string__iface_call() {rt.P("fixture.go:1599:6 flow_defer_call_string__iface_call")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceCall = ctxImplSEIfaceCall{}
	ctxR.Run(ctxS)
}

func flow_defer_call_string__iface_generic_store(p *string, v string) {rt.P("fixture.go:1605:6 flow_defer_call_string__iface_generic_store")
	*p = v
}

func flow_defer_call_string__iface_generic_run(p *string, v string) {rt.P("fixture.go:1609:6 flow_defer_call_string__iface_generic_run")
	defer flow_defer_call_string__iface_generic_store(p, v)
}

func ctxGenSEIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1613:6 ctxGenSEIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__iface_generic_run(&x, a)
	sinkString(x)
}

type ctxRunnerSEIfaceGeneric interface{ Run(src string) }

type ctxImplSEIfaceGeneric struct{}

func (ctxImplSEIfaceGeneric) Run(ctxArg string) {rt.P("fixture.go:1627:30 ctxImplSEIfaceGeneric.Run")
	ctxSIn := ctxArg
	ctxGenSEIfaceGenericIn(ctxSIn)
}

func flow_defer_call_string__iface_generic() {rt.P("fixture.go:1632:6 flow_defer_call_string__iface_generic")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceGeneric = ctxImplSEIfaceGeneric{}
	ctxR.Run(ctxS)
}

func flow_defer_call_string__iface_closure_store(p *string, v string) {rt.P("fixture.go:1638:6 flow_defer_call_string__iface_closure_store")
	*p = v
}

func flow_defer_call_string__iface_closure_run(p *string, v string) {rt.P("fixture.go:1642:6 flow_defer_call_string__iface_closure_run")
	defer flow_defer_call_string__iface_closure_store(p, v)
}

type ctxRunnerSEIfaceClosure interface{ Run(src string) }

type ctxImplSEIfaceClosure struct{}

func (ctxImplSEIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:1650:30 ctxImplSEIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1652:13 func-lit")
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_defer_call_string__iface_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func flow_defer_call_string__iface_closure() {rt.P("fixture.go:1663:6 flow_defer_call_string__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceClosure = ctxImplSEIfaceClosure{}
	ctxR.Run(ctxS)
}

func flow_defer_call_string__closure_call_store(p *string, v string) {rt.P("fixture.go:1669:6 flow_defer_call_string__closure_call_store")
	*p = v
}

func flow_defer_call_string__closure_call_run(p *string, v string) {rt.P("fixture.go:1673:6 flow_defer_call_string__closure_call_run")
	defer flow_defer_call_string__closure_call_store(p, v)
}

func ctxCallSEClosureCallIn(ctxSrc string) {rt.P("fixture.go:1677:6 ctxCallSEClosureCallIn")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__closure_call_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__closure_call() {rt.P("fixture.go:1686:6 flow_defer_call_string__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1688:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSEClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func flow_defer_call_string__closure_generic_store(p *string, v string) {rt.P("fixture.go:1695:6 flow_defer_call_string__closure_generic_store")
	*p = v
}

func flow_defer_call_string__closure_generic_run(p *string, v string) {rt.P("fixture.go:1699:6 flow_defer_call_string__closure_generic_run")
	defer flow_defer_call_string__closure_generic_store(p, v)
}

func ctxGenSEClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:1703:6 ctxGenSEClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__closure_generic_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__closure_generic() {rt.P("fixture.go:1713:6 flow_defer_call_string__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1715:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSEClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

func flow_defer_call_string__closure_iface_store(p *string, v string) {rt.P("fixture.go:1722:6 flow_defer_call_string__closure_iface_store")
	*p = v
}

func flow_defer_call_string__closure_iface_run(p *string, v string) {rt.P("fixture.go:1726:6 flow_defer_call_string__closure_iface_run")
	defer flow_defer_call_string__closure_iface_store(p, v)
}

type ctxRunnerSEClosureIfaceIn interface{ Run(src string) }

type ctxImplSEClosureIfaceIn struct{}

func (ctxImplSEClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1734:32 ctxImplSEClosureIfaceIn.Run")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__closure_iface_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__closure_iface() {rt.P("fixture.go:1743:6 flow_defer_call_string__closure_iface")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1745:11 func-lit")
		ctxSIn := ctxArg
		var ctxRIn ctxRunnerSEClosureIfaceIn = ctxImplSEClosureIfaceIn{}
		ctxRIn.Run(ctxSIn)
	}
	ctxCl()
}

func flow_defer_call_string__field_closure_store(p *string, v string) {rt.P("fixture.go:1753:6 flow_defer_call_string__field_closure_store")
	*p = v
}

func flow_defer_call_string__field_closure_run(p *string, v string) {rt.P("fixture.go:1757:6 flow_defer_call_string__field_closure_run")
	defer flow_defer_call_string__field_closure_store(p, v)
}

type ctxBoxSEFieldClosure struct{ f string }

func flow_defer_call_string__field_closure() {rt.P("fixture.go:1763:6 flow_defer_call_string__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1769:13 func-lit")
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_defer_call_string__field_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func flow_defer_call_string__closure_field_store(p *string, v string) {rt.P("fixture.go:1780:6 flow_defer_call_string__closure_field_store")
	*p = v
}

func flow_defer_call_string__closure_field_run(p *string, v string) {rt.P("fixture.go:1784:6 flow_defer_call_string__closure_field_run")
	defer flow_defer_call_string__closure_field_store(p, v)
}

type ctxBoxSEClosureFieldIn struct{ f string }

func flow_defer_call_string__closure_field() {rt.P("fixture.go:1790:6 flow_defer_call_string__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1792:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSEClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_defer_call_string__closure_field_run(&x, a)
		sinkString(x)
	}
	ctxCl()
}

func flow_defer_call_string__field_iface_store(p *string, v string) {rt.P("fixture.go:1807:6 flow_defer_call_string__field_iface_store")
	*p = v
}

func flow_defer_call_string__field_iface_run(p *string, v string) {rt.P("fixture.go:1811:6 flow_defer_call_string__field_iface_run")
	defer flow_defer_call_string__field_iface_store(p, v)
}

type ctxRunnerSEFieldIfaceIn interface{ Run(src string) }

type ctxImplSEFieldIfaceIn struct{}

func (ctxImplSEFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1819:30 ctxImplSEFieldIfaceIn.Run")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__field_iface_run(&x, a)
	sinkString(x)
}

type ctxBoxSEFieldIface struct{ f string }

func flow_defer_call_string__field_iface() {rt.P("fixture.go:1830:6 flow_defer_call_string__field_iface")
	ctxS := sourceString()
	var ctxB ctxBoxSEFieldIface
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEFieldIfaceIn = ctxImplSEFieldIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call_string__iface_field_store(p *string, v string) {rt.P("fixture.go:1840:6 flow_defer_call_string__iface_field_store")
	*p = v
}

func flow_defer_call_string__iface_field_run(p *string, v string) {rt.P("fixture.go:1844:6 flow_defer_call_string__iface_field_run")
	defer flow_defer_call_string__iface_field_store(p, v)
}

type ctxBoxSEIfaceFieldIn struct{ f string }

type ctxRunnerSEIfaceField interface{ Run(src string) }

type ctxImplSEIfaceField struct{}

func (ctxImplSEIfaceField) Run(ctxArg string) {rt.P("fixture.go:1854:28 ctxImplSEIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSEIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__iface_field_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__iface_field() {rt.P("fixture.go:1867:6 flow_defer_call_string__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceField = ctxImplSEIfaceField{}
	ctxR.Run(ctxS)
}

func flow_defer_call_string__ref_closure_store(p *string, v string) {rt.P("fixture.go:1873:6 flow_defer_call_string__ref_closure_store")
	*p = v
}

func flow_defer_call_string__ref_closure_run(p *string, v string) {rt.P("fixture.go:1877:6 flow_defer_call_string__ref_closure_run")
	defer flow_defer_call_string__ref_closure_store(p, v)
}

func ctxStoreSERefClosure(ctxP *string, ctxV string) {rt.P("fixture.go:1881:6 ctxStoreSERefClosure")
	*ctxP = ctxV
}

func flow_defer_call_string__ref_closure() {rt.P("fixture.go:1885:6 flow_defer_call_string__ref_closure")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefClosure(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:1891:13 func-lit")
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_defer_call_string__ref_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func flow_defer_call_string__closure_ref_store(p *string, v string) {rt.P("fixture.go:1902:6 flow_defer_call_string__closure_ref_store")
	*p = v
}

func flow_defer_call_string__closure_ref_run(p *string, v string) {rt.P("fixture.go:1906:6 flow_defer_call_string__closure_ref_run")
	defer flow_defer_call_string__closure_ref_store(p, v)
}

func ctxStoreSEClosureRefIn(ctxPIn *string, ctxVIn string) {rt.P("fixture.go:1910:6 ctxStoreSEClosureRefIn")
	*ctxPIn = ctxVIn
}

func flow_defer_call_string__closure_ref() {rt.P("fixture.go:1914:6 flow_defer_call_string__closure_ref")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:1916:11 func-lit")
		ctxSIn := ctxArg
		var ctxSlotIn string
		ctxStoreSEClosureRefIn(&ctxSlotIn, ctxSIn)
		ctxSrc := ctxSlotIn
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_defer_call_string__closure_ref_run(&x, a)
		sinkString(x)
	}
	ctxCl()
}

func flow_defer_call_string__ref_iface_store(p *string, v string) {rt.P("fixture.go:1931:6 flow_defer_call_string__ref_iface_store")
	*p = v
}

func flow_defer_call_string__ref_iface_run(p *string, v string) {rt.P("fixture.go:1935:6 flow_defer_call_string__ref_iface_run")
	defer flow_defer_call_string__ref_iface_store(p, v)
}

type ctxRunnerSERefIfaceIn interface{ Run(src string) }

type ctxImplSERefIfaceIn struct{}

func (ctxImplSERefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:1943:28 ctxImplSERefIfaceIn.Run")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__ref_iface_run(&x, a)
	sinkString(x)
}

func ctxStoreSERefIface(ctxP *string, ctxV string) {rt.P("fixture.go:1952:6 ctxStoreSERefIface")
	*ctxP = ctxV
}

func flow_defer_call_string__ref_iface() {rt.P("fixture.go:1956:6 flow_defer_call_string__ref_iface")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSERefIface(&ctxSlot, ctxS)
	ctxArg := ctxSlot
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSERefIfaceIn = ctxImplSERefIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call_string__iface_ref_store(p *string, v string) {rt.P("fixture.go:1966:6 flow_defer_call_string__iface_ref_store")
	*p = v
}

func flow_defer_call_string__iface_ref_run(p *string, v string) {rt.P("fixture.go:1970:6 flow_defer_call_string__iface_ref_run")
	defer flow_defer_call_string__iface_ref_store(p, v)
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
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__iface_ref_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__iface_ref() {rt.P("fixture.go:1995:6 flow_defer_call_string__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceRef = ctxImplSEIfaceRef{}
	ctxR.Run(ctxS)
}

func flow_defer_call_string__closure_closure_store(p *string, v string) {rt.P("fixture.go:2001:6 flow_defer_call_string__closure_closure_store")
	*p = v
}

func flow_defer_call_string__closure_closure_run(p *string, v string) {rt.P("fixture.go:2005:6 flow_defer_call_string__closure_closure_run")
	defer flow_defer_call_string__closure_closure_store(p, v)
}

func flow_defer_call_string__closure_closure() {rt.P("fixture.go:2009:6 flow_defer_call_string__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2011:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2013:14 func-lit")
			x := ""
			a := ctxSrc
			u := "c20"
			_ = u
			flow_defer_call_string__closure_closure_run(&x, a)
			sinkString(x)
		}
		ctxClIn()
	}
	ctxCl()
}

func flow_defer_call_string__iface_iface_store(p *string, v string) {rt.P("fixture.go:2026:6 flow_defer_call_string__iface_iface_store")
	*p = v
}

func flow_defer_call_string__iface_iface_run(p *string, v string) {rt.P("fixture.go:2030:6 flow_defer_call_string__iface_iface_run")
	defer flow_defer_call_string__iface_iface_store(p, v)
}

type ctxRunnerSEIfaceIfaceIn interface{ Run(src string) }

type ctxImplSEIfaceIfaceIn struct{}

func (ctxImplSEIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2038:30 ctxImplSEIfaceIfaceIn.Run")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__iface_iface_run(&x, a)
	sinkString(x)
}

type ctxRunnerSEIfaceIface interface{ Run(src string) }

type ctxImplSEIfaceIface struct{}

func (ctxImplSEIfaceIface) Run(ctxArg string) {rt.P("fixture.go:2051:28 ctxImplSEIfaceIface.Run")
	ctxSIn := ctxArg
	var ctxRIn ctxRunnerSEIfaceIfaceIn = ctxImplSEIfaceIfaceIn{}
	ctxRIn.Run(ctxSIn)
}

func flow_defer_call_string__iface_iface() {rt.P("fixture.go:2057:6 flow_defer_call_string__iface_iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSEIfaceIface = ctxImplSEIfaceIface{}
	ctxR.Run(ctxS)
}

func flow_defer_call_string__generic_generic_store(p *string, v string) {rt.P("fixture.go:2063:6 flow_defer_call_string__generic_generic_store")
	*p = v
}

func flow_defer_call_string__generic_generic_run(p *string, v string) {rt.P("fixture.go:2067:6 flow_defer_call_string__generic_generic_run")
	defer flow_defer_call_string__generic_generic_store(p, v)
}

func ctxGenSEGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2071:6 ctxGenSEGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__generic_generic_run(&x, a)
	sinkString(x)
}

func flow_defer_call_string__generic_generic() {rt.P("fixture.go:2081:6 flow_defer_call_string__generic_generic")
	ctxS := sourceString()
	ctxGenSEGenericGeneric(ctxS)
}

func ctxGenSEGenericGeneric[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2086:6 ctxGenSEGenericGeneric")
	ctxArg := string(ctxP)
	ctxSIn := ctxArg
	ctxGenSEGenericGenericIn(ctxSIn)
}

func ctrl_2__call_generic_store(p *string, v string) {rt.P("fixture.go:2092:6 ctrl_2__call_generic_store")
	*p = v
}

func ctrl_2__call_generic_run(p *string, v string) {rt.P("fixture.go:2096:6 ctrl_2__call_generic_run")
	defer ctrl_2__call_generic_store(p, v)
}

func ctxGenSCCallGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2100:6 ctxGenSCCallGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__call_generic_run(&x, a)
	sinkString(x)
}

func ctxCallSCCallGeneric(ctxArg string) {rt.P("fixture.go:2110:6 ctxCallSCCallGeneric")
	ctxSIn := ctxArg
	ctxGenSCCallGenericIn(ctxSIn)
}

func ctrl_2__call_generic() {rt.P("fixture.go:2115:6 ctrl_2__call_generic")
	ctxS := sourceString()
	ctxCallSCCallGeneric(ctxS)
}

func ctrl_2__call_iface_store(p *string, v string) {rt.P("fixture.go:2120:6 ctrl_2__call_iface_store")
	*p = v
}

func ctrl_2__call_iface_run(p *string, v string) {rt.P("fixture.go:2124:6 ctrl_2__call_iface_run")
	defer ctrl_2__call_iface_store(p, v)
}

type ctxRunnerSCCallIfaceIn interface{ Run(src string) }

type ctxImplSCCallIfaceIn struct{}

func (ctxImplSCCallIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2132:29 ctxImplSCCallIfaceIn.Run")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__call_iface_run(&x, a)
	sinkString(x)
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

func ctrl_2__call_closure_store(p *string, v string) {rt.P("fixture.go:2152:6 ctrl_2__call_closure_store")
	*p = v
}

func ctrl_2__call_closure_run(p *string, v string) {rt.P("fixture.go:2156:6 ctrl_2__call_closure_run")
	defer ctrl_2__call_closure_store(p, v)
}

func ctxCallSCCallClosure(ctxArg string) {rt.P("fixture.go:2160:6 ctxCallSCCallClosure")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2162:13 func-lit")
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__call_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func ctrl_2__call_closure() {rt.P("fixture.go:2173:6 ctrl_2__call_closure")
	ctxS := sourceString()
	ctxCallSCCallClosure(ctxS)
}

func ctrl_2__generic_call_store(p *string, v string) {rt.P("fixture.go:2178:6 ctrl_2__generic_call_store")
	*p = v
}

func ctrl_2__generic_call_run(p *string, v string) {rt.P("fixture.go:2182:6 ctrl_2__generic_call_run")
	defer ctrl_2__generic_call_store(p, v)
}

func ctxCallSCGenericCallIn(ctxSrc string) {rt.P("fixture.go:2186:6 ctxCallSCGenericCallIn")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__generic_call_run(&x, a)
	sinkString(x)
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

func ctrl_2__generic_iface_store(p *string, v string) {rt.P("fixture.go:2206:6 ctrl_2__generic_iface_store")
	*p = v
}

func ctrl_2__generic_iface_run(p *string, v string) {rt.P("fixture.go:2210:6 ctrl_2__generic_iface_run")
	defer ctrl_2__generic_iface_store(p, v)
}

type ctxRunnerSCGenericIfaceIn interface{ Run(src string) }

type ctxImplSCGenericIfaceIn struct{}

func (ctxImplSCGenericIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2218:32 ctxImplSCGenericIfaceIn.Run")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__generic_iface_run(&x, a)
	sinkString(x)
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

func ctrl_2__generic_closure_store(p *string, v string) {rt.P("fixture.go:2239:6 ctrl_2__generic_closure_store")
	*p = v
}

func ctrl_2__generic_closure_run(p *string, v string) {rt.P("fixture.go:2243:6 ctrl_2__generic_closure_run")
	defer ctrl_2__generic_closure_store(p, v)
}

func ctrl_2__generic_closure() {rt.P("fixture.go:2247:6 ctrl_2__generic_closure")
	ctxS := sourceString()
	ctxGenSCGenericClosure(ctxS)
}

func ctxGenSCGenericClosure[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:2252:6 ctxGenSCGenericClosure")
	ctxArg := string(ctxP)
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2255:13 func-lit")
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__generic_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func ctrl_2__iface_call_store(p *string, v string) {rt.P("fixture.go:2266:6 ctrl_2__iface_call_store")
	*p = v
}

func ctrl_2__iface_call_run(p *string, v string) {rt.P("fixture.go:2270:6 ctrl_2__iface_call_run")
	defer ctrl_2__iface_call_store(p, v)
}

func ctxCallSCIfaceCallIn(ctxSrc string) {rt.P("fixture.go:2274:6 ctxCallSCIfaceCallIn")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__iface_call_run(&x, a)
	sinkString(x)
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

func ctrl_2__iface_generic_store(p *string, v string) {rt.P("fixture.go:2298:6 ctrl_2__iface_generic_store")
	*p = v
}

func ctrl_2__iface_generic_run(p *string, v string) {rt.P("fixture.go:2302:6 ctrl_2__iface_generic_run")
	defer ctrl_2__iface_generic_store(p, v)
}

func ctxGenSCIfaceGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2306:6 ctxGenSCIfaceGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__iface_generic_run(&x, a)
	sinkString(x)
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

func ctrl_2__iface_closure_store(p *string, v string) {rt.P("fixture.go:2331:6 ctrl_2__iface_closure_store")
	*p = v
}

func ctrl_2__iface_closure_run(p *string, v string) {rt.P("fixture.go:2335:6 ctrl_2__iface_closure_run")
	defer ctrl_2__iface_closure_store(p, v)
}

type ctxRunnerSCIfaceClosure interface{ Run(src string) }

type ctxImplSCIfaceClosure struct{}

func (ctxImplSCIfaceClosure) Run(ctxArg string) {rt.P("fixture.go:2343:30 ctxImplSCIfaceClosure.Run")
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2345:13 func-lit")
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__iface_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func ctrl_2__iface_closure() {rt.P("fixture.go:2356:6 ctrl_2__iface_closure")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceClosure = ctxImplSCIfaceClosure{}
	ctxR.Run(ctxS)
}

func ctrl_2__closure_call_store(p *string, v string) {rt.P("fixture.go:2362:6 ctrl_2__closure_call_store")
	*p = v
}

func ctrl_2__closure_call_run(p *string, v string) {rt.P("fixture.go:2366:6 ctrl_2__closure_call_run")
	defer ctrl_2__closure_call_store(p, v)
}

func ctxCallSCClosureCallIn(ctxSrc string) {rt.P("fixture.go:2370:6 ctxCallSCClosureCallIn")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__closure_call_run(&x, a)
	sinkString(x)
}

func ctrl_2__closure_call() {rt.P("fixture.go:2379:6 ctrl_2__closure_call")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2381:11 func-lit")
		ctxSIn := ctxArg
		ctxCallSCClosureCallIn(ctxSIn)
	}
	ctxCl()
}

func ctrl_2__closure_generic_store(p *string, v string) {rt.P("fixture.go:2388:6 ctrl_2__closure_generic_store")
	*p = v
}

func ctrl_2__closure_generic_run(p *string, v string) {rt.P("fixture.go:2392:6 ctrl_2__closure_generic_run")
	defer ctrl_2__closure_generic_store(p, v)
}

func ctxGenSCClosureGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2396:6 ctxGenSCClosureGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__closure_generic_run(&x, a)
	sinkString(x)
}

func ctrl_2__closure_generic() {rt.P("fixture.go:2406:6 ctrl_2__closure_generic")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2408:11 func-lit")
		ctxSIn := ctxArg
		ctxGenSCClosureGenericIn(ctxSIn)
	}
	ctxCl()
}

func ctrl_2__closure_iface_store(p *string, v string) {rt.P("fixture.go:2415:6 ctrl_2__closure_iface_store")
	*p = v
}

func ctrl_2__closure_iface_run(p *string, v string) {rt.P("fixture.go:2419:6 ctrl_2__closure_iface_run")
	defer ctrl_2__closure_iface_store(p, v)
}

type ctxRunnerSCClosureIfaceIn interface{ Run(src string) }

type ctxImplSCClosureIfaceIn struct{}

func (ctxImplSCClosureIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2427:32 ctxImplSCClosureIfaceIn.Run")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__closure_iface_run(&x, a)
	sinkString(x)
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

func ctrl_2__field_closure_store(p *string, v string) {rt.P("fixture.go:2446:6 ctrl_2__field_closure_store")
	*p = v
}

func ctrl_2__field_closure_run(p *string, v string) {rt.P("fixture.go:2450:6 ctrl_2__field_closure_run")
	defer ctrl_2__field_closure_store(p, v)
}

type ctxBoxSCFieldClosure struct{ f string }

func ctrl_2__field_closure() {rt.P("fixture.go:2456:6 ctrl_2__field_closure")
	ctxS := sourceString()
	var ctxB ctxBoxSCFieldClosure
	ctxB.f = ctxS
	ctxArg := ctxB.f
	ctxSrc := ctxArg
	ctxClIn := func() {rt.P("fixture.go:2462:13 func-lit")
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__field_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func ctrl_2__closure_field_store(p *string, v string) {rt.P("fixture.go:2473:6 ctrl_2__closure_field_store")
	*p = v
}

func ctrl_2__closure_field_run(p *string, v string) {rt.P("fixture.go:2477:6 ctrl_2__closure_field_run")
	defer ctrl_2__closure_field_store(p, v)
}

type ctxBoxSCClosureFieldIn struct{ f string }

func ctrl_2__closure_field() {rt.P("fixture.go:2483:6 ctrl_2__closure_field")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2485:11 func-lit")
		ctxSIn := ctxArg
		var ctxBIn ctxBoxSCClosureFieldIn
		ctxBIn.f = ctxSIn
		ctxSrc := ctxBIn.f
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__closure_field_run(&x, a)
		sinkString(x)
	}
	ctxCl()
}

func ctrl_2__field_iface_store(p *string, v string) {rt.P("fixture.go:2500:6 ctrl_2__field_iface_store")
	*p = v
}

func ctrl_2__field_iface_run(p *string, v string) {rt.P("fixture.go:2504:6 ctrl_2__field_iface_run")
	defer ctrl_2__field_iface_store(p, v)
}

type ctxRunnerSCFieldIfaceIn interface{ Run(src string) }

type ctxImplSCFieldIfaceIn struct{}

func (ctxImplSCFieldIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2512:30 ctxImplSCFieldIfaceIn.Run")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__field_iface_run(&x, a)
	sinkString(x)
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

func ctrl_2__iface_field_store(p *string, v string) {rt.P("fixture.go:2533:6 ctrl_2__iface_field_store")
	*p = v
}

func ctrl_2__iface_field_run(p *string, v string) {rt.P("fixture.go:2537:6 ctrl_2__iface_field_run")
	defer ctrl_2__iface_field_store(p, v)
}

type ctxBoxSCIfaceFieldIn struct{ f string }

type ctxRunnerSCIfaceField interface{ Run(src string) }

type ctxImplSCIfaceField struct{}

func (ctxImplSCIfaceField) Run(ctxArg string) {rt.P("fixture.go:2547:28 ctxImplSCIfaceField.Run")
	ctxSIn := ctxArg
	var ctxBIn ctxBoxSCIfaceFieldIn
	ctxBIn.f = ctxSIn
	ctxSrc := ctxBIn.f
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__iface_field_run(&x, a)
	sinkString(x)
}

func ctrl_2__iface_field() {rt.P("fixture.go:2560:6 ctrl_2__iface_field")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceField = ctxImplSCIfaceField{}
	ctxR.Run(ctxS)
}

func ctrl_2__ref_closure_store(p *string, v string) {rt.P("fixture.go:2566:6 ctrl_2__ref_closure_store")
	*p = v
}

func ctrl_2__ref_closure_run(p *string, v string) {rt.P("fixture.go:2570:6 ctrl_2__ref_closure_run")
	defer ctrl_2__ref_closure_store(p, v)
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
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__ref_closure_run(&x, a)
		sinkString(x)
	}
	ctxClIn()
}

func ctrl_2__closure_ref_store(p *string, v string) {rt.P("fixture.go:2595:6 ctrl_2__closure_ref_store")
	*p = v
}

func ctrl_2__closure_ref_run(p *string, v string) {rt.P("fixture.go:2599:6 ctrl_2__closure_ref_run")
	defer ctrl_2__closure_ref_store(p, v)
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
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__closure_ref_run(&x, a)
		sinkString(x)
	}
	ctxCl()
}

func ctrl_2__ref_iface_store(p *string, v string) {rt.P("fixture.go:2624:6 ctrl_2__ref_iface_store")
	*p = v
}

func ctrl_2__ref_iface_run(p *string, v string) {rt.P("fixture.go:2628:6 ctrl_2__ref_iface_run")
	defer ctrl_2__ref_iface_store(p, v)
}

type ctxRunnerSCRefIfaceIn interface{ Run(src string) }

type ctxImplSCRefIfaceIn struct{}

func (ctxImplSCRefIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2636:28 ctxImplSCRefIfaceIn.Run")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__ref_iface_run(&x, a)
	sinkString(x)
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

func ctrl_2__iface_ref_store(p *string, v string) {rt.P("fixture.go:2659:6 ctrl_2__iface_ref_store")
	*p = v
}

func ctrl_2__iface_ref_run(p *string, v string) {rt.P("fixture.go:2663:6 ctrl_2__iface_ref_run")
	defer ctrl_2__iface_ref_store(p, v)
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
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__iface_ref_run(&x, a)
	sinkString(x)
}

func ctrl_2__iface_ref() {rt.P("fixture.go:2688:6 ctrl_2__iface_ref")
	ctxS := sourceString()
	var ctxR ctxRunnerSCIfaceRef = ctxImplSCIfaceRef{}
	ctxR.Run(ctxS)
}

func ctrl_2__closure_closure_store(p *string, v string) {rt.P("fixture.go:2694:6 ctrl_2__closure_closure_store")
	*p = v
}

func ctrl_2__closure_closure_run(p *string, v string) {rt.P("fixture.go:2698:6 ctrl_2__closure_closure_run")
	defer ctrl_2__closure_closure_store(p, v)
}

func ctrl_2__closure_closure() {rt.P("fixture.go:2702:6 ctrl_2__closure_closure")
	ctxArg := sourceString()
	ctxCl := func() {rt.P("fixture.go:2704:11 func-lit")
		ctxSrc := ctxArg
		ctxClIn := func() {rt.P("fixture.go:2706:14 func-lit")
			x := ""
			a := "c10"
			u := ctxSrc
			_ = u
			ctrl_2__closure_closure_run(&x, a)
			sinkString(x)
		}
		ctxClIn()
	}
	ctxCl()
}

func ctrl_2__iface_iface_store(p *string, v string) {rt.P("fixture.go:2719:6 ctrl_2__iface_iface_store")
	*p = v
}

func ctrl_2__iface_iface_run(p *string, v string) {rt.P("fixture.go:2723:6 ctrl_2__iface_iface_run")
	defer ctrl_2__iface_iface_store(p, v)
}

type ctxRunnerSCIfaceIfaceIn interface{ Run(src string) }

type ctxImplSCIfaceIfaceIn struct{}

func (ctxImplSCIfaceIfaceIn) Run(ctxSrc string) {rt.P("fixture.go:2731:30 ctxImplSCIfaceIfaceIn.Run")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__iface_iface_run(&x, a)
	sinkString(x)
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

func ctrl_2__generic_generic_store(p *string, v string) {rt.P("fixture.go:2756:6 ctrl_2__generic_generic_store")
	*p = v
}

func ctrl_2__generic_generic_run(p *string, v string) {rt.P("fixture.go:2760:6 ctrl_2__generic_generic_run")
	defer ctrl_2__generic_generic_store(p, v)
}

func ctxGenSCGenericGenericIn[ctxTIn ~string](ctxPIn ctxTIn) {rt.P("fixture.go:2764:6 ctxGenSCGenericGenericIn")
	ctxSrc := string(ctxPIn)
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__generic_generic_run(&x, a)
	sinkString(x)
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
	"flow_defer_call__call_generic": flow_defer_call__call_generic,
	"flow_defer_call__call_iface": flow_defer_call__call_iface,
	"flow_defer_call__call_closure": flow_defer_call__call_closure,
	"flow_defer_call__generic_call": flow_defer_call__generic_call,
	"flow_defer_call__generic_iface": flow_defer_call__generic_iface,
	"flow_defer_call__generic_closure": flow_defer_call__generic_closure,
	"flow_defer_call__iface_call": flow_defer_call__iface_call,
	"flow_defer_call__iface_generic": flow_defer_call__iface_generic,
	"flow_defer_call__iface_closure": flow_defer_call__iface_closure,
	"flow_defer_call__closure_call": flow_defer_call__closure_call,
	"flow_defer_call__closure_generic": flow_defer_call__closure_generic,
	"flow_defer_call__closure_iface": flow_defer_call__closure_iface,
	"flow_defer_call__field_closure": flow_defer_call__field_closure,
	"flow_defer_call__closure_field": flow_defer_call__closure_field,
	"flow_defer_call__field_iface": flow_defer_call__field_iface,
	"flow_defer_call__iface_field": flow_defer_call__iface_field,
	"flow_defer_call__ref_closure": flow_defer_call__ref_closure,
	"flow_defer_call__closure_ref": flow_defer_call__closure_ref,
	"flow_defer_call__ref_iface": flow_defer_call__ref_iface,
	"flow_defer_call__iface_ref": flow_defer_call__iface_ref,
	"flow_defer_call__closure_closure": flow_defer_call__closure_closure,
	"flow_defer_call__iface_iface": flow_defer_call__iface_iface,
	"flow_defer_call__generic_generic": flow_defer_call__generic_generic,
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
	"flow_defer_call_string__call_generic": flow_defer_call_string__call_generic,
	"flow_defer_call_string__call_iface": flow_defer_call_string__call_iface,
	"flow_defer_call_string__call_closure": flow_defer_call_string__call_closure,
	"flow_defer_call_string__generic_call": flow_defer_call_string__generic_call,
	"flow_defer_call_string__generic_iface": flow_defer_call_string__generic_iface,
	"flow_defer_call_string__generic_closure": flow_defer_call_string__generic_closure,
	"flow_defer_call_string__iface_call": flow_defer_call_string__iface_call,
	"flow_defer_call_string__iface_generic": flow_defer_call_string__iface_generic,
	"flow_defer_call_string__iface_closure": flow_defer_call_string__iface_closure,
	"flow_defer_call_string__closure_call": flow_defer_call_string__closure_call,
	"flow_defer_call_string__closure_generic": flow_defer_call_string__closure_generic,
	"flow_defer_call_string__closure_iface": flow_defer_call_string__closure_iface,
	"flow_defer_call_string__field_closure": flow_defer_call_string__field_closure,
	"flow_defer_call_string__closure_field": flow_defer_call_string__closure_field,
	"flow_defer_call_string__field_iface": flow_defer_call_string__field_iface,
	"flow_defer_call_string__iface_field": flow_defer_call_string__iface_field,
	"flow_defer_call_string__ref_closure": flow_defer_call_string__ref_closure,
	"flow_defer_call_string__closure_ref": flow_defer_call_string__closure_ref,
	"flow_defer_call_string__ref_iface": flow_defer_call_string__ref_iface,
	"flow_defer_call_string__iface_ref": flow_defer_call_string__iface_ref,
	"flow_defer_call_string__closure_closure": flow_defer_call_string__closure_closure,
	"flow_defer_call_string__iface_iface": flow_defer_call_string__iface_iface,
	"flow_defer_call_string__generic_generic": flow_defer_call_string__generic_generic,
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
