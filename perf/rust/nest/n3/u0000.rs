use crate::bench::{sink, source, sink_string, source_string};

pub struct T0 {
    pub v: i64,
}

pub struct ST0 {
    pub v: String,
}

pub struct T1 {
    pub inner: Box<crate::u0000::T0>,
    pub v: i64,
}

pub struct ST1 {
    pub inner: Box<crate::u0000::ST0>,
    pub v: String,
}

pub struct T2 {
    pub inner: Box<crate::u0000::T1>,
    pub v: i64,
}

pub struct ST2 {
    pub inner: Box<crate::u0000::ST1>,
    pub v: String,
}

pub struct T3 {
    pub inner: Box<crate::u0000::T2>,
    pub v: i64,
}

pub struct ST3 {
    pub inner: Box<crate::u0000::ST2>,
    pub v: String,
}

pub fn build() -> crate::u0000::T3 {
    let t0 = crate::u0000::T0 { v: source(0) };
    let t1 = crate::u0000::T1 { inner: Box::new(t0), v: source(1) };
    let t2 = crate::u0000::T2 { inner: Box::new(t1), v: source(2) };
    let t3 = crate::u0000::T3 { inner: Box::new(t2), v: source(3) };
    t3
}

pub fn read(t3: &crate::u0000::T3) {
    sink(3, t3.v);
    let t2: &crate::u0000::T2 = &t3.inner;
    sink(2, t2.v);
    let t1: &crate::u0000::T1 = &t2.inner;
    sink(1, t1.v);
    let t0: &crate::u0000::T0 = &t1.inner;
    sink(0, t0.v);
}

pub fn s_build() -> crate::u0000::ST3 {
    let t0 = crate::u0000::ST0 { v: source_string(0) };
    let t1 = crate::u0000::ST1 { inner: Box::new(t0), v: source_string(1) };
    let t2 = crate::u0000::ST2 { inner: Box::new(t1), v: source_string(2) };
    let t3 = crate::u0000::ST3 { inner: Box::new(t2), v: source_string(3) };
    t3
}

pub fn s_read(t3: &crate::u0000::ST3) {
    sink_string(3, &t3.v);
    let t2: &crate::u0000::ST2 = &t3.inner;
    sink_string(2, &t2.v);
    let t1: &crate::u0000::ST1 = &t2.inner;
    sink_string(1, &t1.v);
    let t0: &crate::u0000::ST0 = &t1.inner;
    sink_string(0, &t0.v);
}
