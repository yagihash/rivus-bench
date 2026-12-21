package main

var calls int

type handler func(int)

func wrap0(next handler) handler {
	return func(r int) {
		calls++
		next(r)
	}
}

func drop(next handler) handler {
	return func(int) { next(0) }
}

func build0(h handler) handler {
	return wrap0(h)
}

func cbuild0(h handler) handler {
	return drop(h)
}

type s_handler func(string)

func s_wrap0(next s_handler) s_handler {
	return func(r string) {
		calls++
		next(r)
	}
}

func s_drop(next s_handler) s_handler {
	return func(string) { next("") }
}

func s_build0(h s_handler) s_handler {
	return s_wrap0(h)
}

func s_cbuild0(h s_handler) s_handler {
	return s_drop(h)
}
