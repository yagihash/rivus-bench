package wraplib

func Wrap10(f func() int) int {
	return Wrap9(func() int { return f() })
}

func SWrap10(f func() string) string {
	return SWrap9(func() string { return f() })
}

func Wrap11(f func() int) int {
	return Wrap10(func() int { return f() })
}

func SWrap11(f func() string) string {
	return SWrap10(func() string { return f() })
}

func Wrap12(f func() int) int {
	return Wrap11(func() int { return f() })
}

func SWrap12(f func() string) string {
	return SWrap11(func() string { return f() })
}
