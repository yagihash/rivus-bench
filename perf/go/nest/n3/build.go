package main

func build() *T3 {
	t0 := &T0{v: source(0)}
	t1 := &T1{inner: t0, v: source(1)}
	t2 := &T2{inner: t1, v: source(2)}
	return &T3{inner: t2, v: source(3)}
}

func read(t3 *T3) {
	d2 := t3.inner
	d1 := d2.inner
	d0 := d1.inner
	sink(3, t3.v)
	sink(2, d2.v)
	sink(1, d1.v)
	sink(0, d0.v)
}

func s_build() *s_T3 {
	t0 := &s_T0{v: sourceString(0)}
	t1 := &s_T1{inner: t0, v: sourceString(1)}
	t2 := &s_T2{inner: t1, v: sourceString(2)}
	return &s_T3{inner: t2, v: sourceString(3)}
}

func s_read(t3 *s_T3) {
	d2 := t3.inner
	d1 := d2.inner
	d0 := d1.inner
	sinkString(3, t3.v)
	sinkString(2, d2.v)
	sinkString(1, d1.v)
	sinkString(0, d0.v)
}
