package p2

import (
	"scalebench/bench"
)

func C8(x, y int) {
	bench.Sink(8, x)
	C9(x, y)
}

func SC8(x, y string) {
	bench.SinkString(8, x)
	SC9(x, y)
}

func C9(x, y int) {
	bench.Sink(9, x)
	C10(x, y)
}

func SC9(x, y string) {
	bench.SinkString(9, x)
	SC10(x, y)
}

func C10(x, y int) {
	bench.Sink(10, x)
	C11(x, y)
}

func SC10(x, y string) {
	bench.SinkString(10, x)
	SC11(x, y)
}

func C11(x, y int) {
	bench.Sink(11, x)
	bench.Sink(12, y)
	z := 0
	if x >= 0 {
		z = 1
	}
	bench.Sink(13, z)
}

func SC11(x, y string) {
	bench.SinkString(11, x)
	bench.SinkString(12, y)
	z := ""
	if len(x) > 5 {
		z = "a"
	}
	bench.SinkString(13, z)
}
