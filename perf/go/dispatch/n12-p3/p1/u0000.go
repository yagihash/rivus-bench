package p1

import (
	"scalebench/api"
	"scalebench/bench"
)

type A4 struct{ c int }

func (a A4) Apply(x int) int { return x + a.c }

func U4() {
	var o api.Op = A4{c: 14}
	bench.Sink(4, o.Apply(bench.Source(4)))
}

type SA4 struct{ c string }

func (a SA4) Apply(x string) string { return x + a.c }

func SU4() {
	var o api.SOp = SA4{c: "14"}
	bench.SinkString(4, o.Apply(bench.SourceString(4)))
}

type A5 struct{ c int }

func (a A5) Apply(x int) int { return x + a.c }

func U5() {
	var o api.Op = A5{c: 15}
	bench.Sink(5, o.Apply(bench.Source(5)))
}

type SA5 struct{ c string }

func (a SA5) Apply(x string) string { return x + a.c }

func SU5() {
	var o api.SOp = SA5{c: "15"}
	bench.SinkString(5, o.Apply(bench.SourceString(5)))
}

type A6 struct{ c int }

func (a A6) Apply(x int) int { return x + a.c }

func U6() {
	var o api.Op = A6{c: 16}
	bench.Sink(6, o.Apply(bench.Source(6)))
}

type SA6 struct{ c string }

func (a SA6) Apply(x string) string { return x + a.c }

func SU6() {
	var o api.SOp = SA6{c: "16"}
	bench.SinkString(6, o.Apply(bench.SourceString(6)))
}

type A7 struct{ c int }

func (a A7) Apply(x int) int { return x + a.c }

func U7() {
	var o api.Op = A7{c: 17}
	bench.Sink(7, o.Apply(bench.Source(7)))
}

type SA7 struct{ c string }

func (a SA7) Apply(x string) string { return x + a.c }

func SU7() {
	var o api.SOp = SA7{c: "17"}
	bench.SinkString(7, o.Apply(bench.SourceString(7)))
}
