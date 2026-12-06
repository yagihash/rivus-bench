use crate::bench::{sink, source, sink_string, source_string};

pub struct T10 {
    pub inner: Box<crate::u0001::T9>,
    pub v: i64,
}

pub struct ST10 {
    pub inner: Box<crate::u0001::ST9>,
    pub v: String,
}

pub struct T11 {
    pub inner: Box<crate::u0002::T10>,
    pub v: i64,
}

pub struct ST11 {
    pub inner: Box<crate::u0002::ST10>,
    pub v: String,
}

pub struct T12 {
    pub inner: Box<crate::u0002::T11>,
    pub v: i64,
}

pub struct ST12 {
    pub inner: Box<crate::u0002::ST11>,
    pub v: String,
}

pub fn build() -> crate::u0002::T12 {
    let t0 = crate::u0000::T0 { v: source(0) };
    let t1 = crate::u0000::T1 { inner: Box::new(t0), v: source(1) };
    let t2 = crate::u0000::T2 { inner: Box::new(t1), v: source(2) };
    let t3 = crate::u0000::T3 { inner: Box::new(t2), v: source(3) };
    let t4 = crate::u0000::T4 { inner: Box::new(t3), v: source(4) };
    let t5 = crate::u0001::T5 { inner: Box::new(t4), v: source(5) };
    let t6 = crate::u0001::T6 { inner: Box::new(t5), v: source(6) };
    let t7 = crate::u0001::T7 { inner: Box::new(t6), v: source(7) };
    let t8 = crate::u0001::T8 { inner: Box::new(t7), v: source(8) };
    let t9 = crate::u0001::T9 { inner: Box::new(t8), v: source(9) };
    let t10 = crate::u0002::T10 { inner: Box::new(t9), v: source(10) };
    let t11 = crate::u0002::T11 { inner: Box::new(t10), v: source(11) };
    let t12 = crate::u0002::T12 { inner: Box::new(t11), v: source(12) };
    t12
}

pub fn read(t12: &crate::u0002::T12) {
    sink(12, t12.v);
    let t11: &crate::u0002::T11 = &t12.inner;
    sink(11, t11.v);
    let t10: &crate::u0002::T10 = &t11.inner;
    sink(10, t10.v);
    let t9: &crate::u0001::T9 = &t10.inner;
    sink(9, t9.v);
    let t8: &crate::u0001::T8 = &t9.inner;
    sink(8, t8.v);
    let t7: &crate::u0001::T7 = &t8.inner;
    sink(7, t7.v);
    let t6: &crate::u0001::T6 = &t7.inner;
    sink(6, t6.v);
    let t5: &crate::u0001::T5 = &t6.inner;
    sink(5, t5.v);
    let t4: &crate::u0000::T4 = &t5.inner;
    sink(4, t4.v);
    let t3: &crate::u0000::T3 = &t4.inner;
    sink(3, t3.v);
    let t2: &crate::u0000::T2 = &t3.inner;
    sink(2, t2.v);
    let t1: &crate::u0000::T1 = &t2.inner;
    sink(1, t1.v);
    let t0: &crate::u0000::T0 = &t1.inner;
    sink(0, t0.v);
}

pub fn s_build() -> crate::u0002::ST12 {
    let t0 = crate::u0000::ST0 { v: source_string(0) };
    let t1 = crate::u0000::ST1 { inner: Box::new(t0), v: source_string(1) };
    let t2 = crate::u0000::ST2 { inner: Box::new(t1), v: source_string(2) };
    let t3 = crate::u0000::ST3 { inner: Box::new(t2), v: source_string(3) };
    let t4 = crate::u0000::ST4 { inner: Box::new(t3), v: source_string(4) };
    let t5 = crate::u0001::ST5 { inner: Box::new(t4), v: source_string(5) };
    let t6 = crate::u0001::ST6 { inner: Box::new(t5), v: source_string(6) };
    let t7 = crate::u0001::ST7 { inner: Box::new(t6), v: source_string(7) };
    let t8 = crate::u0001::ST8 { inner: Box::new(t7), v: source_string(8) };
    let t9 = crate::u0001::ST9 { inner: Box::new(t8), v: source_string(9) };
    let t10 = crate::u0002::ST10 { inner: Box::new(t9), v: source_string(10) };
    let t11 = crate::u0002::ST11 { inner: Box::new(t10), v: source_string(11) };
    let t12 = crate::u0002::ST12 { inner: Box::new(t11), v: source_string(12) };
    t12
}

pub fn s_read(t12: &crate::u0002::ST12) {
    sink_string(12, &t12.v);
    let t11: &crate::u0002::ST11 = &t12.inner;
    sink_string(11, &t11.v);
    let t10: &crate::u0002::ST10 = &t11.inner;
    sink_string(10, &t10.v);
    let t9: &crate::u0001::ST9 = &t10.inner;
    sink_string(9, &t9.v);
    let t8: &crate::u0001::ST8 = &t9.inner;
    sink_string(8, &t8.v);
    let t7: &crate::u0001::ST7 = &t8.inner;
    sink_string(7, &t7.v);
    let t6: &crate::u0001::ST6 = &t7.inner;
    sink_string(6, &t6.v);
    let t5: &crate::u0001::ST5 = &t6.inner;
    sink_string(5, &t5.v);
    let t4: &crate::u0000::ST4 = &t5.inner;
    sink_string(4, &t4.v);
    let t3: &crate::u0000::ST3 = &t4.inner;
    sink_string(3, &t3.v);
    let t2: &crate::u0000::ST2 = &t3.inner;
    sink_string(2, &t2.v);
    let t1: &crate::u0000::ST1 = &t2.inner;
    sink_string(1, &t1.v);
    let t0: &crate::u0000::ST0 = &t1.inner;
    sink_string(0, &t0.v);
}
