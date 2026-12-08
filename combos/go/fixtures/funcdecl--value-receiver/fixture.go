package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funcdecl--value-receiver/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowVal_flow_receiver_copy__call struct{ n int }

func (c flowVal_flow_receiver_copy__call) get() int {rt.P("fixture.go:16:43 flowVal_flow_receiver_copy__call.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__call) bump(d int) int {rt.P("fixture.go:20:43 flowVal_flow_receiver_copy__call.bump")
	c.n += d
	return c.n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:25:6 ctxCallE")
	c := flowVal_flow_receiver_copy__call{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func flow_receiver_copy__call() {rt.P("fixture.go:36:6 flow_receiver_copy__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowVal_flow_receiver_copy__generic struct{ n int }

func (c flowVal_flow_receiver_copy__generic) get() int {rt.P("fixture.go:43:46 flowVal_flow_receiver_copy__generic.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__generic) bump(d int) int {rt.P("fixture.go:47:46 flowVal_flow_receiver_copy__generic.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__generic() {rt.P("fixture.go:52:6 flow_receiver_copy__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:57:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := flowVal_flow_receiver_copy__generic{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy__file struct{ n int }

func (c flowVal_flow_receiver_copy__file) get() int {rt.P("fixture.go:71:43 flowVal_flow_receiver_copy__file.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__file) bump(d int) int {rt.P("fixture.go:75:43 flowVal_flow_receiver_copy__file.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__file() {rt.P("fixture.go:80:6 flow_receiver_copy__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_receiver_copy__pkg() {rt.P("fixture.go:85:6 flow_receiver_copy__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowVal_flow_receiver_copy__closure struct{ n int }

func (c flowVal_flow_receiver_copy__closure) get() int {rt.P("fixture.go:92:46 flowVal_flow_receiver_copy__closure.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__closure) bump(d int) int {rt.P("fixture.go:96:46 flowVal_flow_receiver_copy__closure.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__closure() {rt.P("fixture.go:101:6 flow_receiver_copy__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:103:11 func-lit")
		c := flowVal_flow_receiver_copy__closure{n: ctxSrc}
		d := 20
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		sink(r)
	}
	ctxCl()
}

type flowVal_flow_receiver_copy__iface struct{ n int }

func (c flowVal_flow_receiver_copy__iface) get() int {rt.P("fixture.go:118:44 flowVal_flow_receiver_copy__iface.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__iface) bump(d int) int {rt.P("fixture.go:122:44 flowVal_flow_receiver_copy__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:131:17 ctxImplE.Run")
	c := flowVal_flow_receiver_copy__iface{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func flow_receiver_copy__iface() {rt.P("fixture.go:142:6 flow_receiver_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowVal_flow_receiver_copy__field struct{ n int }

func (c flowVal_flow_receiver_copy__field) get() int {rt.P("fixture.go:150:44 flowVal_flow_receiver_copy__field.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__field) bump(d int) int {rt.P("fixture.go:154:44 flowVal_flow_receiver_copy__field.bump")
	c.n += d
	return c.n
}

type ctxBoxE struct{ f int }

func flow_receiver_copy__field() {rt.P("fixture.go:161:6 flow_receiver_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowVal_flow_receiver_copy__field{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy__elem struct{ n int }

func (c flowVal_flow_receiver_copy__elem) get() int {rt.P("fixture.go:178:43 flowVal_flow_receiver_copy__elem.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__elem) bump(d int) int {rt.P("fixture.go:182:43 flowVal_flow_receiver_copy__elem.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__elem() {rt.P("fixture.go:187:6 flow_receiver_copy__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := flowVal_flow_receiver_copy__elem{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy__ref struct{ n int }

func (c flowVal_flow_receiver_copy__ref) get() int {rt.P("fixture.go:203:42 flowVal_flow_receiver_copy__ref.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__ref) bump(d int) int {rt.P("fixture.go:207:42 flowVal_flow_receiver_copy__ref.bump")
	c.n += d
	return c.n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:212:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_receiver_copy__ref() {rt.P("fixture.go:216:6 flow_receiver_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowVal_flow_receiver_copy__ref{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__call struct{ n int }

func (c flowVal_ctrl_1__call) get() int {rt.P("fixture.go:233:31 flowVal_ctrl_1__call.get")
	return c.n
}

func (c flowVal_ctrl_1__call) bump(d int) int {rt.P("fixture.go:237:31 flowVal_ctrl_1__call.bump")
	c.n += d
	return c.n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:242:6 ctxCallC")
	c := flowVal_ctrl_1__call{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:253:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowVal_ctrl_1__generic struct{ n int }

func (c flowVal_ctrl_1__generic) get() int {rt.P("fixture.go:260:34 flowVal_ctrl_1__generic.get")
	return c.n
}

func (c flowVal_ctrl_1__generic) bump(d int) int {rt.P("fixture.go:264:34 flowVal_ctrl_1__generic.bump")
	c.n += d
	return c.n
}

func ctrl_1__generic() {rt.P("fixture.go:269:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:274:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := flowVal_ctrl_1__generic{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__file struct{ n int }

func (c flowVal_ctrl_1__file) get() int {rt.P("fixture.go:288:31 flowVal_ctrl_1__file.get")
	return c.n
}

func (c flowVal_ctrl_1__file) bump(d int) int {rt.P("fixture.go:292:31 flowVal_ctrl_1__file.bump")
	c.n += d
	return c.n
}

func ctrl_1__file() {rt.P("fixture.go:297:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:302:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowVal_ctrl_1__closure struct{ n int }

func (c flowVal_ctrl_1__closure) get() int {rt.P("fixture.go:309:34 flowVal_ctrl_1__closure.get")
	return c.n
}

func (c flowVal_ctrl_1__closure) bump(d int) int {rt.P("fixture.go:313:34 flowVal_ctrl_1__closure.bump")
	c.n += d
	return c.n
}

func ctrl_1__closure() {rt.P("fixture.go:318:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:320:11 func-lit")
		c := flowVal_ctrl_1__closure{n: 10}
		d := ctxSrc
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		sink(r)
	}
	ctxCl()
}

type flowVal_ctrl_1__iface struct{ n int }

func (c flowVal_ctrl_1__iface) get() int {rt.P("fixture.go:335:32 flowVal_ctrl_1__iface.get")
	return c.n
}

func (c flowVal_ctrl_1__iface) bump(d int) int {rt.P("fixture.go:339:32 flowVal_ctrl_1__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:348:17 ctxImplC.Run")
	c := flowVal_ctrl_1__iface{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:359:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowVal_ctrl_1__field struct{ n int }

func (c flowVal_ctrl_1__field) get() int {rt.P("fixture.go:367:32 flowVal_ctrl_1__field.get")
	return c.n
}

func (c flowVal_ctrl_1__field) bump(d int) int {rt.P("fixture.go:371:32 flowVal_ctrl_1__field.bump")
	c.n += d
	return c.n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:378:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowVal_ctrl_1__field{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__elem struct{ n int }

func (c flowVal_ctrl_1__elem) get() int {rt.P("fixture.go:395:31 flowVal_ctrl_1__elem.get")
	return c.n
}

func (c flowVal_ctrl_1__elem) bump(d int) int {rt.P("fixture.go:399:31 flowVal_ctrl_1__elem.bump")
	c.n += d
	return c.n
}

func ctrl_1__elem() {rt.P("fixture.go:404:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := flowVal_ctrl_1__elem{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__ref struct{ n int }

func (c flowVal_ctrl_1__ref) get() int {rt.P("fixture.go:420:30 flowVal_ctrl_1__ref.get")
	return c.n
}

func (c flowVal_ctrl_1__ref) bump(d int) int {rt.P("fixture.go:424:30 flowVal_ctrl_1__ref.bump")
	c.n += d
	return c.n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:429:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:433:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowVal_ctrl_1__ref{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy_string__call struct{ n string }

func (c flowVal_flow_receiver_copy_string__call) get() string {rt.P("fixture.go:450:50 flowVal_flow_receiver_copy_string__call.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__call) bump(d string) string {rt.P("fixture.go:454:50 flowVal_flow_receiver_copy_string__call.bump")
	c.n += d
	return c.n
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:459:6 ctxCallSE")
	c := flowVal_flow_receiver_copy_string__call{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func flow_receiver_copy_string__call() {rt.P("fixture.go:470:6 flow_receiver_copy_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowVal_flow_receiver_copy_string__generic struct{ n string }

func (c flowVal_flow_receiver_copy_string__generic) get() string {rt.P("fixture.go:477:53 flowVal_flow_receiver_copy_string__generic.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__generic) bump(d string) string {rt.P("fixture.go:481:53 flowVal_flow_receiver_copy_string__generic.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy_string__generic() {rt.P("fixture.go:486:6 flow_receiver_copy_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:491:6 ctxGenSE")
	ctxSrc := string(ctxP)
	c := flowVal_flow_receiver_copy_string__generic{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_flow_receiver_copy_string__file struct{ n string }

func (c flowVal_flow_receiver_copy_string__file) get() string {rt.P("fixture.go:505:50 flowVal_flow_receiver_copy_string__file.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__file) bump(d string) string {rt.P("fixture.go:509:50 flowVal_flow_receiver_copy_string__file.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy_string__file() {rt.P("fixture.go:514:6 flow_receiver_copy_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_receiver_copy_string__pkg() {rt.P("fixture.go:519:6 flow_receiver_copy_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowVal_flow_receiver_copy_string__closure struct{ n string }

func (c flowVal_flow_receiver_copy_string__closure) get() string {rt.P("fixture.go:526:53 flowVal_flow_receiver_copy_string__closure.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__closure) bump(d string) string {rt.P("fixture.go:530:53 flowVal_flow_receiver_copy_string__closure.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy_string__closure() {rt.P("fixture.go:535:6 flow_receiver_copy_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:537:11 func-lit")
		c := flowVal_flow_receiver_copy_string__closure{n: ctxSrc}
		d := "c20"
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		sinkString(r)
	}
	ctxCl()
}

type flowVal_flow_receiver_copy_string__iface struct{ n string }

func (c flowVal_flow_receiver_copy_string__iface) get() string {rt.P("fixture.go:552:51 flowVal_flow_receiver_copy_string__iface.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__iface) bump(d string) string {rt.P("fixture.go:556:51 flowVal_flow_receiver_copy_string__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:565:18 ctxImplSE.Run")
	c := flowVal_flow_receiver_copy_string__iface{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func flow_receiver_copy_string__iface() {rt.P("fixture.go:576:6 flow_receiver_copy_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowVal_flow_receiver_copy_string__field struct{ n string }

func (c flowVal_flow_receiver_copy_string__field) get() string {rt.P("fixture.go:584:51 flowVal_flow_receiver_copy_string__field.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__field) bump(d string) string {rt.P("fixture.go:588:51 flowVal_flow_receiver_copy_string__field.bump")
	c.n += d
	return c.n
}

type ctxBoxSE struct{ f string }

func flow_receiver_copy_string__field() {rt.P("fixture.go:595:6 flow_receiver_copy_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowVal_flow_receiver_copy_string__field{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_flow_receiver_copy_string__elem struct{ n string }

func (c flowVal_flow_receiver_copy_string__elem) get() string {rt.P("fixture.go:612:50 flowVal_flow_receiver_copy_string__elem.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__elem) bump(d string) string {rt.P("fixture.go:616:50 flowVal_flow_receiver_copy_string__elem.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy_string__elem() {rt.P("fixture.go:621:6 flow_receiver_copy_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	c := flowVal_flow_receiver_copy_string__elem{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_flow_receiver_copy_string__ref struct{ n string }

func (c flowVal_flow_receiver_copy_string__ref) get() string {rt.P("fixture.go:637:49 flowVal_flow_receiver_copy_string__ref.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__ref) bump(d string) string {rt.P("fixture.go:641:49 flowVal_flow_receiver_copy_string__ref.bump")
	c.n += d
	return c.n
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:646:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_receiver_copy_string__ref() {rt.P("fixture.go:650:6 flow_receiver_copy_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowVal_flow_receiver_copy_string__ref{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_ctrl_2__call struct{ n string }

func (c flowVal_ctrl_2__call) get() string {rt.P("fixture.go:667:31 flowVal_ctrl_2__call.get")
	return c.n
}

func (c flowVal_ctrl_2__call) bump(d string) string {rt.P("fixture.go:671:31 flowVal_ctrl_2__call.bump")
	c.n += d
	return c.n
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:676:6 ctxCallSC")
	c := flowVal_ctrl_2__call{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:687:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowVal_ctrl_2__generic struct{ n string }

func (c flowVal_ctrl_2__generic) get() string {rt.P("fixture.go:694:34 flowVal_ctrl_2__generic.get")
	return c.n
}

func (c flowVal_ctrl_2__generic) bump(d string) string {rt.P("fixture.go:698:34 flowVal_ctrl_2__generic.bump")
	c.n += d
	return c.n
}

func ctrl_2__generic() {rt.P("fixture.go:703:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:708:6 ctxGenSC")
	ctxSrc := string(ctxP)
	c := flowVal_ctrl_2__generic{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_ctrl_2__file struct{ n string }

func (c flowVal_ctrl_2__file) get() string {rt.P("fixture.go:722:31 flowVal_ctrl_2__file.get")
	return c.n
}

func (c flowVal_ctrl_2__file) bump(d string) string {rt.P("fixture.go:726:31 flowVal_ctrl_2__file.bump")
	c.n += d
	return c.n
}

func ctrl_2__file() {rt.P("fixture.go:731:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:736:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowVal_ctrl_2__closure struct{ n string }

func (c flowVal_ctrl_2__closure) get() string {rt.P("fixture.go:743:34 flowVal_ctrl_2__closure.get")
	return c.n
}

func (c flowVal_ctrl_2__closure) bump(d string) string {rt.P("fixture.go:747:34 flowVal_ctrl_2__closure.bump")
	c.n += d
	return c.n
}

func ctrl_2__closure() {rt.P("fixture.go:752:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:754:11 func-lit")
		c := flowVal_ctrl_2__closure{n: "c10"}
		d := ctxSrc
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		sinkString(r)
	}
	ctxCl()
}

type flowVal_ctrl_2__iface struct{ n string }

func (c flowVal_ctrl_2__iface) get() string {rt.P("fixture.go:769:32 flowVal_ctrl_2__iface.get")
	return c.n
}

func (c flowVal_ctrl_2__iface) bump(d string) string {rt.P("fixture.go:773:32 flowVal_ctrl_2__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:782:18 ctxImplSC.Run")
	c := flowVal_ctrl_2__iface{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:793:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowVal_ctrl_2__field struct{ n string }

func (c flowVal_ctrl_2__field) get() string {rt.P("fixture.go:801:32 flowVal_ctrl_2__field.get")
	return c.n
}

func (c flowVal_ctrl_2__field) bump(d string) string {rt.P("fixture.go:805:32 flowVal_ctrl_2__field.bump")
	c.n += d
	return c.n
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:812:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowVal_ctrl_2__field{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_ctrl_2__elem struct{ n string }

func (c flowVal_ctrl_2__elem) get() string {rt.P("fixture.go:829:31 flowVal_ctrl_2__elem.get")
	return c.n
}

func (c flowVal_ctrl_2__elem) bump(d string) string {rt.P("fixture.go:833:31 flowVal_ctrl_2__elem.bump")
	c.n += d
	return c.n
}

func ctrl_2__elem() {rt.P("fixture.go:838:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	c := flowVal_ctrl_2__elem{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_ctrl_2__ref struct{ n string }

func (c flowVal_ctrl_2__ref) get() string {rt.P("fixture.go:854:30 flowVal_ctrl_2__ref.get")
	return c.n
}

func (c flowVal_ctrl_2__ref) bump(d string) string {rt.P("fixture.go:858:30 flowVal_ctrl_2__ref.bump")
	c.n += d
	return c.n
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:863:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:867:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowVal_ctrl_2__ref{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_receiver_copy__call": flow_receiver_copy__call,
	"flow_receiver_copy__generic": flow_receiver_copy__generic,
	"flow_receiver_copy__file": flow_receiver_copy__file,
	"flow_receiver_copy__pkg": flow_receiver_copy__pkg,
	"flow_receiver_copy__closure": flow_receiver_copy__closure,
	"flow_receiver_copy__iface": flow_receiver_copy__iface,
	"flow_receiver_copy__field": flow_receiver_copy__field,
	"flow_receiver_copy__elem": flow_receiver_copy__elem,
	"flow_receiver_copy__ref": flow_receiver_copy__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_receiver_copy_string__call": flow_receiver_copy_string__call,
	"flow_receiver_copy_string__generic": flow_receiver_copy_string__generic,
	"flow_receiver_copy_string__file": flow_receiver_copy_string__file,
	"flow_receiver_copy_string__pkg": flow_receiver_copy_string__pkg,
	"flow_receiver_copy_string__closure": flow_receiver_copy_string__closure,
	"flow_receiver_copy_string__iface": flow_receiver_copy_string__iface,
	"flow_receiver_copy_string__field": flow_receiver_copy_string__field,
	"flow_receiver_copy_string__elem": flow_receiver_copy_string__elem,
	"flow_receiver_copy_string__ref": flow_receiver_copy_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
