package p1

import (
	"scalebench/bench"
	"scalebench/p2"
)

func C4(x, y int) {
	bench.Sink(4, x)
	C5(x, y)
}

func SC4(x, y string) {
	bench.SinkString(4, x)
	SC5(x, y)
}

func C5(x, y int) {
	bench.Sink(5, x)
	C6(x, y)
}

func SC5(x, y string) {
	bench.SinkString(5, x)
	SC6(x, y)
}

func C6(x, y int) {
	bench.Sink(6, x)
	C7(x, y)
}

func SC6(x, y string) {
	bench.SinkString(6, x)
	SC7(x, y)
}

func C7(x, y int) {
	bench.Sink(7, x)
	p2.C8(x, y)
}

func SC7(x, y string) {
	bench.SinkString(7, x)
	p2.SC8(x, y)
}
