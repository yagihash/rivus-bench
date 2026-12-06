package main

type Op interface{ apply(x int) int }

type A0 struct{ c int }

func (a A0) apply(x int) int { return x + a.c }

func u0() {
	var o Op = A0{c: 10}
	sink(0, o.apply(source(0)))
}

type A1 struct{ c int }

func (a A1) apply(x int) int { return x + a.c }

func u1() {
	var o Op = A1{c: 11}
	sink(1, o.apply(source(1)))
}

type A2 struct{ c int }

func (a A2) apply(x int) int { return x + a.c }

func u2() {
	var o Op = A2{c: 12}
	sink(2, o.apply(source(2)))
}

type A3 struct{ c int }

func (a A3) apply(x int) int { return x + a.c }

func u3() {
	var o Op = A3{c: 13}
	sink(3, o.apply(source(3)))
}

type A4 struct{ c int }

func (a A4) apply(x int) int { return x + a.c }

func u4() {
	var o Op = A4{c: 14}
	sink(4, o.apply(source(4)))
}

type s_Op interface{ apply(x string) string }

type s_A0 struct{ c string }

func (a s_A0) apply(x string) string { return x + a.c }

func s_u0() {
	var o s_Op = s_A0{c: "10"}
	sinkString(0, o.apply(sourceString(0)))
}

type s_A1 struct{ c string }

func (a s_A1) apply(x string) string { return x + a.c }

func s_u1() {
	var o s_Op = s_A1{c: "11"}
	sinkString(1, o.apply(sourceString(1)))
}

type s_A2 struct{ c string }

func (a s_A2) apply(x string) string { return x + a.c }

func s_u2() {
	var o s_Op = s_A2{c: "12"}
	sinkString(2, o.apply(sourceString(2)))
}

type s_A3 struct{ c string }

func (a s_A3) apply(x string) string { return x + a.c }

func s_u3() {
	var o s_Op = s_A3{c: "13"}
	sinkString(3, o.apply(sourceString(3)))
}

type s_A4 struct{ c string }

func (a s_A4) apply(x string) string { return x + a.c }

func s_u4() {
	var o s_Op = s_A4{c: "14"}
	sinkString(4, o.apply(sourceString(4)))
}
