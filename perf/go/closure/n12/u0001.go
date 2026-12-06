package main

func u5() {
	k := source(5)
	f := func(x int) int { return x + k }
	sink(5, apply(f, 1))
}

func s_u5() {
	k := sourceString(5)
	f := func(x string) string { return x + k }
	sinkString(5, s_apply(f, "a"))
}

func u6() {
	k := source(6)
	f := func(x int) int { return x + k }
	sink(6, apply(f, 1))
}

func s_u6() {
	k := sourceString(6)
	f := func(x string) string { return x + k }
	sinkString(6, s_apply(f, "a"))
}

func u7() {
	k := source(7)
	f := func(x int) int { return x + k }
	sink(7, apply(f, 1))
}

func s_u7() {
	k := sourceString(7)
	f := func(x string) string { return x + k }
	sinkString(7, s_apply(f, "a"))
}

func u8() {
	k := source(8)
	f := func(x int) int { return x + k }
	sink(8, apply(f, 1))
}

func s_u8() {
	k := sourceString(8)
	f := func(x string) string { return x + k }
	sinkString(8, s_apply(f, "a"))
}

func u9() {
	k := source(9)
	f := func(x int) int { return x + k }
	sink(9, apply(f, 1))
}

func s_u9() {
	k := sourceString(9)
	f := func(x string) string { return x + k }
	sinkString(9, s_apply(f, "a"))
}
