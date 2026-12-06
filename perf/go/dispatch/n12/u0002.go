package main

type A10 struct{ c int }

func (a A10) apply(x int) int { return x + a.c }

func u10() {
	var o Op = A10{c: 20}
	sink(10, o.apply(source(10)))
}

type A11 struct{ c int }

func (a A11) apply(x int) int { return x + a.c }

func u11() {
	var o Op = A11{c: 21}
	sink(11, o.apply(source(11)))
}

type s_A10 struct{ c string }

func (a s_A10) apply(x string) string { return x + a.c }

func s_u10() {
	var o s_Op = s_A10{c: "20"}
	sinkString(10, o.apply(sourceString(10)))
}

type s_A11 struct{ c string }

func (a s_A11) apply(x string) string { return x + a.c }

func s_u11() {
	var o s_Op = s_A11{c: "21"}
	sinkString(11, o.apply(sourceString(11)))
}
