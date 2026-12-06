package p0

import (
	"scalebench/bench"
	"scalebench/p1"
)

func C0(x, y int) {
	bench.Sink(0, x)
	C1(x, y)
}

func SC0(x, y string) {
	bench.SinkString(0, x)
	SC1(x, y)
}

func C1(x, y int) {
	bench.Sink(1, x)
	C2(x, y)
}

func SC1(x, y string) {
	bench.SinkString(1, x)
	SC2(x, y)
}

func C2(x, y int) {
	bench.Sink(2, x)
	C3(x, y)
}

func SC2(x, y string) {
	bench.SinkString(2, x)
	SC3(x, y)
}

func C3(x, y int) {
	bench.Sink(3, x)
	p1.C4(x, y)
}

func SC3(x, y string) {
	bench.SinkString(3, x)
	p1.SC4(x, y)
}
