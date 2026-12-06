package p2

import (
	"scalebench/api"
	"scalebench/bench"
)

type A8 struct{ c int }

func (a A8) Apply(x int) int { return x + a.c }

func U8() {
	var o api.Op = A8{c: 18}
	bench.Sink(8, o.Apply(bench.Source(8)))
}

type SA8 struct{ c string }

func (a SA8) Apply(x string) string { return x + a.c }

func SU8() {
	var o api.SOp = SA8{c: "18"}
	bench.SinkString(8, o.Apply(bench.SourceString(8)))
}

type A9 struct{ c int }

func (a A9) Apply(x int) int { return x + a.c }

func U9() {
	var o api.Op = A9{c: 19}
	bench.Sink(9, o.Apply(bench.Source(9)))
}

type SA9 struct{ c string }

func (a SA9) Apply(x string) string { return x + a.c }

func SU9() {
	var o api.SOp = SA9{c: "19"}
	bench.SinkString(9, o.Apply(bench.SourceString(9)))
}

type A10 struct{ c int }

func (a A10) Apply(x int) int { return x + a.c }

func U10() {
	var o api.Op = A10{c: 20}
	bench.Sink(10, o.Apply(bench.Source(10)))
}

type SA10 struct{ c string }

func (a SA10) Apply(x string) string { return x + a.c }

func SU10() {
	var o api.SOp = SA10{c: "20"}
	bench.SinkString(10, o.Apply(bench.SourceString(10)))
}

type A11 struct{ c int }

func (a A11) Apply(x int) int { return x + a.c }

func U11() {
	var o api.Op = A11{c: 21}
	bench.Sink(11, o.Apply(bench.Source(11)))
}

type SA11 struct{ c string }

func (a SA11) Apply(x string) string { return x + a.c }

func SU11() {
	var o api.SOp = SA11{c: "21"}
	bench.SinkString(11, o.Apply(bench.SourceString(11)))
}
