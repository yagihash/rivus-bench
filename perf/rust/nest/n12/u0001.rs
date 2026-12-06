use crate::bench::{sink, source, sink_string, source_string};

pub struct T5 {
    pub inner: Box<crate::u0000::T4>,
    pub v: i64,
}

pub struct ST5 {
    pub inner: Box<crate::u0000::ST4>,
    pub v: String,
}

pub struct T6 {
    pub inner: Box<crate::u0001::T5>,
    pub v: i64,
}

pub struct ST6 {
    pub inner: Box<crate::u0001::ST5>,
    pub v: String,
}

pub struct T7 {
    pub inner: Box<crate::u0001::T6>,
    pub v: i64,
}

pub struct ST7 {
    pub inner: Box<crate::u0001::ST6>,
    pub v: String,
}

pub struct T8 {
    pub inner: Box<crate::u0001::T7>,
    pub v: i64,
}

pub struct ST8 {
    pub inner: Box<crate::u0001::ST7>,
    pub v: String,
}

pub struct T9 {
    pub inner: Box<crate::u0001::T8>,
    pub v: i64,
}

pub struct ST9 {
    pub inner: Box<crate::u0001::ST8>,
    pub v: String,
}
