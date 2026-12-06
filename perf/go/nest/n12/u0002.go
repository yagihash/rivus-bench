package main

type T10 struct {
	inner *T9
	v int
}

type s_T10 struct {
	inner *s_T9
	v string
}

type T11 struct {
	inner *T10
	v int
}

type s_T11 struct {
	inner *s_T10
	v string
}

type T12 struct {
	inner *T11
	v int
}

type s_T12 struct {
	inner *s_T11
	v string
}
