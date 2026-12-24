package main

import "example.invalid/adapterlib"

func logged(v int) {
	sink(1, v)
}

func build(tag int) adapterlib.Driver {
	other := source(2)
	var d adapterlib.Driver = &adapterlib.Real{F0: source(0), F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap0{Next: d, Log: func(v int) { logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap1{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap2{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap3{Next: d, Log: func(v int) { logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap4{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap5{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap6{Next: d, Log: func(v int) { logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap7{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap8{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap9{Next: d, Log: func(v int) { logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.Wrap10{Next: d, F0: tag, F1: other, F2: other, F3: other}
	return d
}

func u0() {
	build(source(1)).Transact(func(v int) { sink(0, v) })
}

func s_logged(v string) {
	sinkString(1, v)
}

func s_build(tag string) adapterlib.SDriver {
	other := sourceString(2)
	var d adapterlib.SDriver = &adapterlib.SReal{F0: sourceString(0), F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap0{Next: d, Log: func(v string) { s_logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap1{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap2{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap3{Next: d, Log: func(v string) { s_logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap4{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap5{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap6{Next: d, Log: func(v string) { s_logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap7{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap8{Next: d, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap9{Next: d, Log: func(v string) { s_logged(v) }, F0: tag, F1: other, F2: other, F3: other}
	d = &adapterlib.SWrap10{Next: d, F0: tag, F1: other, F2: other, F3: other}
	return d
}

func s_u0() {
	s_build(sourceString(1)).Transact(func(v string) { sinkString(0, v) })
}
