package main

func logged(v int) {
	sink(1, v)
}

func build(tag int) Driver {
	other := source(2)
	var d Driver = &Real{F0: source(0), F1: other, F2: other, F3: other}
	d = &Wrap0{Next: d, Log: func(v int) { logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &Wrap1{Next: d, F0: tag, F1: other, F2: other, F3: other}
	return d
}

func u0() {
	build(source(1)).Transact(func(v int) { sink(0, v) })
}

func s_logged(v string) {
	sinkString(1, v)
}

func s_build(tag string) SDriver {
	other := sourceString(2)
	var d SDriver = &SReal{F0: sourceString(0), F1: other, F2: other, F3: other}
	d = &SWrap0{Next: d, Log: func(v string) { s_logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &SWrap1{Next: d, F0: tag, F1: other, F2: other, F3: other}
	return d
}

func s_u0() {
	s_build(sourceString(1)).Transact(func(v string) { sinkString(0, v) })
}
