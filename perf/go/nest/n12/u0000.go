package main

type T0 struct{ v int }

type s_T0 struct{ v string }

type T1 struct {
	inner *T0
	v int
}

type s_T1 struct {
	inner *s_T0
	v string
}

type T2 struct {
	inner *T1
	v int
}

type s_T2 struct {
	inner *s_T1
	v string
}

type T3 struct {
	inner *T2
	v int
}

type s_T3 struct {
	inner *s_T2
	v string
}

type T4 struct {
	inner *T3
	v int
}

type s_T4 struct {
	inner *s_T3
	v string
}
