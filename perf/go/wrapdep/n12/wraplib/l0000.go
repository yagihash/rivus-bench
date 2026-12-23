package wraplib

func Wrap0(f func() int) int {
	return f()
}

func SWrap0(f func() string) string {
	return f()
}

func Wrap1(f func() int) int {
	return Wrap0(func() int { return f() })
}

func SWrap1(f func() string) string {
	return SWrap0(func() string { return f() })
}

func Wrap2(f func() int) int {
	return Wrap1(func() int { return f() })
}

func SWrap2(f func() string) string {
	return SWrap1(func() string { return f() })
}

func Wrap3(f func() int) int {
	return Wrap2(func() int { return f() })
}

func SWrap3(f func() string) string {
	return SWrap2(func() string { return f() })
}

func Wrap4(f func() int) int {
	return Wrap3(func() int { return f() })
}

func SWrap4(f func() string) string {
	return SWrap3(func() string { return f() })
}
