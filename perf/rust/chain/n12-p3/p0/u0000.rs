use crate::bench::{sink, source, sink_string, source_string};

pub fn c0(x: i64, y: i64) {
    sink(0, x);
    crate::p0::u0000::c1(x, y);
}

pub fn s_c0(x: &str, y: &str) {
    sink_string(0, x);
    crate::p0::u0000::s_c1(x, y);
}

pub fn c1(x: i64, y: i64) {
    sink(1, x);
    crate::p0::u0000::c2(x, y);
}

pub fn s_c1(x: &str, y: &str) {
    sink_string(1, x);
    crate::p0::u0000::s_c2(x, y);
}

pub fn c2(x: i64, y: i64) {
    sink(2, x);
    crate::p0::u0000::c3(x, y);
}

pub fn s_c2(x: &str, y: &str) {
    sink_string(2, x);
    crate::p0::u0000::s_c3(x, y);
}

pub fn c3(x: i64, y: i64) {
    sink(3, x);
    crate::p1::u0000::c4(x, y);
}

pub fn s_c3(x: &str, y: &str) {
    sink_string(3, x);
    crate::p1::u0000::s_c4(x, y);
}
