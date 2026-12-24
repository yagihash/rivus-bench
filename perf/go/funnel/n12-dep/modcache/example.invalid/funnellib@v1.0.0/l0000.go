package funnellib

func Run(fn func() int) int {
	return exec1(func() int { return fn() })
}

func exec1(f func() int) int {
	return f()
}

func SRun(fn func() string) string {
	return s_exec1(func() string { return fn() })
}

func s_exec1(f func() string) string {
	return f()
}
