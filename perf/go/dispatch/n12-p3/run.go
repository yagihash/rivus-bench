package main

import (
	"scalebench/p0"
	"scalebench/p1"
	"scalebench/p2"
)

func run_int() {
	p0.U0()
	p0.U1()
	p0.U2()
	p0.U3()
	p1.U4()
	p1.U5()
	p1.U6()
	p1.U7()
	p2.U8()
	p2.U9()
	p2.U10()
	p2.U11()
}

func run_string() {
	p0.SU0()
	p0.SU1()
	p0.SU2()
	p0.SU3()
	p1.SU4()
	p1.SU5()
	p1.SU6()
	p1.SU7()
	p2.SU8()
	p2.SU9()
	p2.SU10()
	p2.SU11()
}

var lanes = []lane{
	{"int", 12, run_int},
	{"string", 12, run_string},
}
