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

pub struct T4 {
    pub inner: Box<crate::u0000::T3>,
    pub v: i64,
}

pub struct ST4 {
    pub inner: Box<crate::u0000::ST3>,
    pub v: String,
}
