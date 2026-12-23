package wraplib

func Wrap5(f func() int) int {
	return Wrap4(func() int { return f() })
}

func SWrap5(f func() string) string {
	return SWrap4(func() string { return f() })
}

func Wrap6(f func() int) int {
	return Wrap5(func() int { return f() })
}

func SWrap6(f func() string) string {
	return SWrap5(func() string { return f() })
}

func Wrap7(f func() int) int {
	return Wrap6(func() int { return f() })
}

func SWrap7(f func() string) string {
	return SWrap6(func() string { return f() })
}

func Wrap8(f func() int) int {
	return Wrap7(func() int { return f() })
}

func SWrap8(f func() string) string {
	return SWrap7(func() string { return f() })
}

func Wrap9(f func() int) int {
	return Wrap8(func() int { return f() })
}

func SWrap9(f func() string) string {
	return SWrap8(func() string { return f() })
}
