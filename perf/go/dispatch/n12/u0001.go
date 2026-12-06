package main

type A5 struct{ c int }

func (a A5) apply(x int) int { return x + a.c }

func u5() {
	var o Op = A5{c: 15}
	sink(5, o.apply(source(5)))
}

type A6 struct{ c int }

func (a A6) apply(x int) int { return x + a.c }

func u6() {
	var o Op = A6{c: 16}
	sink(6, o.apply(source(6)))
}

type A7 struct{ c int }

func (a A7) apply(x int) int { return x + a.c }

func u7() {
	var o Op = A7{c: 17}
	sink(7, o.apply(source(7)))
}

type A8 struct{ c int }

func (a A8) apply(x int) int { return x + a.c }

func u8() {
	var o Op = A8{c: 18}
	sink(8, o.apply(source(8)))
}

type A9 struct{ c int }

func (a A9) apply(x int) int { return x + a.c }

func u9() {
	var o Op = A9{c: 19}
	sink(9, o.apply(source(9)))
}

type s_A5 struct{ c string }

func (a s_A5) apply(x string) string { return x + a.c }

func s_u5() {
	var o s_Op = s_A5{c: "15"}
	sinkString(5, o.apply(sourceString(5)))
}

type s_A6 struct{ c string }

func (a s_A6) apply(x string) string { return x + a.c }

func s_u6() {
	var o s_Op = s_A6{c: "16"}
	sinkString(6, o.apply(sourceString(6)))
}

type s_A7 struct{ c string }

func (a s_A7) apply(x string) string { return x + a.c }

func s_u7() {
	var o s_Op = s_A7{c: "17"}
	sinkString(7, o.apply(sourceString(7)))
}

type s_A8 struct{ c string }

func (a s_A8) apply(x string) string { return x + a.c }

func s_u8() {
	var o s_Op = s_A8{c: "18"}
	sinkString(8, o.apply(sourceString(8)))
}

type s_A9 struct{ c string }

func (a s_A9) apply(x string) string { return x + a.c }

func s_u9() {
	var o s_Op = s_A9{c: "19"}
	sinkString(9, o.apply(sourceString(9)))
}
