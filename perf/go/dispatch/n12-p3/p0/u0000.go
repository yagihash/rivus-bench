package p0

import (
	"scalebench/api"
	"scalebench/bench"
)

type A0 struct{ c int }

func (a A0) Apply(x int) int { return x + a.c }

func U0() {
	var o api.Op = A0{c: 10}
	bench.Sink(0, o.Apply(bench.Source(0)))
}

type SA0 struct{ c string }

func (a SA0) Apply(x string) string { return x + a.c }

func SU0() {
	var o api.SOp = SA0{c: "10"}
	bench.SinkString(0, o.Apply(bench.SourceString(0)))
}

type A1 struct{ c int }

func (a A1) Apply(x int) int { return x + a.c }

func U1() {
	var o api.Op = A1{c: 11}
	bench.Sink(1, o.Apply(bench.Source(1)))
}

type SA1 struct{ c string }

func (a SA1) Apply(x string) string { return x + a.c }

func SU1() {
	var o api.SOp = SA1{c: "11"}
	bench.SinkString(1, o.Apply(bench.SourceString(1)))
}

type A2 struct{ c int }

func (a A2) Apply(x int) int { return x + a.c }

func U2() {
	var o api.Op = A2{c: 12}
	bench.Sink(2, o.Apply(bench.Source(2)))
}

type SA2 struct{ c string }

func (a SA2) Apply(x string) string { return x + a.c }

func SU2() {
	var o api.SOp = SA2{c: "12"}
	bench.SinkString(2, o.Apply(bench.SourceString(2)))
}

type A3 struct{ c int }

func (a A3) Apply(x int) int { return x + a.c }

func U3() {
	var o api.Op = A3{c: 13}
	bench.Sink(3, o.Apply(bench.Source(3)))
}

type SA3 struct{ c string }

func (a SA3) Apply(x string) string { return x + a.c }

func SU3() {
	var o api.SOp = SA3{c: "13"}
	bench.SinkString(3, o.Apply(bench.SourceString(3)))
}
