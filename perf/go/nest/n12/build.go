package main

func build() *T12 {
	t0 := &T0{v: source(0)}
	t1 := &T1{inner: t0, v: source(1)}
	t2 := &T2{inner: t1, v: source(2)}
	t3 := &T3{inner: t2, v: source(3)}
	t4 := &T4{inner: t3, v: source(4)}
	t5 := &T5{inner: t4, v: source(5)}
	t6 := &T6{inner: t5, v: source(6)}
	t7 := &T7{inner: t6, v: source(7)}
	t8 := &T8{inner: t7, v: source(8)}
	t9 := &T9{inner: t8, v: source(9)}
	t10 := &T10{inner: t9, v: source(10)}
	t11 := &T11{inner: t10, v: source(11)}
	return &T12{inner: t11, v: source(12)}
}

func read(t12 *T12) {
	d11 := t12.inner
	d10 := d11.inner
	d9 := d10.inner
	d8 := d9.inner
	d7 := d8.inner
	d6 := d7.inner
	d5 := d6.inner
	d4 := d5.inner
	d3 := d4.inner
	d2 := d3.inner
	d1 := d2.inner
	d0 := d1.inner
	sink(12, t12.v)
	sink(11, d11.v)
	sink(10, d10.v)
	sink(9, d9.v)
	sink(8, d8.v)
	sink(7, d7.v)
	sink(6, d6.v)
	sink(5, d5.v)
	sink(4, d4.v)
	sink(3, d3.v)
	sink(2, d2.v)
	sink(1, d1.v)
	sink(0, d0.v)
}

func s_build() *s_T12 {
	t0 := &s_T0{v: sourceString(0)}
	t1 := &s_T1{inner: t0, v: sourceString(1)}
	t2 := &s_T2{inner: t1, v: sourceString(2)}
	t3 := &s_T3{inner: t2, v: sourceString(3)}
	t4 := &s_T4{inner: t3, v: sourceString(4)}
	t5 := &s_T5{inner: t4, v: sourceString(5)}
	t6 := &s_T6{inner: t5, v: sourceString(6)}
	t7 := &s_T7{inner: t6, v: sourceString(7)}
	t8 := &s_T8{inner: t7, v: sourceString(8)}
	t9 := &s_T9{inner: t8, v: sourceString(9)}
	t10 := &s_T10{inner: t9, v: sourceString(10)}
	t11 := &s_T11{inner: t10, v: sourceString(11)}
	return &s_T12{inner: t11, v: sourceString(12)}
}

func s_read(t12 *s_T12) {
	d11 := t12.inner
	d10 := d11.inner
	d9 := d10.inner
	d8 := d9.inner
	d7 := d8.inner
	d6 := d7.inner
	d5 := d6.inner
	d4 := d5.inner
	d3 := d4.inner
	d2 := d3.inner
	d1 := d2.inner
	d0 := d1.inner
	sinkString(12, t12.v)
	sinkString(11, d11.v)
	sinkString(10, d10.v)
	sinkString(9, d9.v)
	sinkString(8, d8.v)
	sinkString(7, d7.v)
	sinkString(6, d6.v)
	sinkString(5, d5.v)
	sinkString(4, d4.v)
	sinkString(3, d3.v)
	sinkString(2, d2.v)
	sinkString(1, d1.v)
	sinkString(0, d0.v)
}
