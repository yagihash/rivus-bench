package main

type T5 struct {
	inner *T4
	v int
}

type s_T5 struct {
	inner *s_T4
	v string
}

type T6 struct {
	inner *T5
	v int
}

type s_T6 struct {
	inner *s_T5
	v string
}

type T7 struct {
	inner *T6
	v int
}

type s_T7 struct {
	inner *s_T6
	v string
}

type T8 struct {
	inner *T7
	v int
}

type s_T8 struct {
	inner *s_T7
	v string
}

type T9 struct {
	inner *T8
	v int
}

type s_T9 struct {
	inner *s_T8
	v string
}
