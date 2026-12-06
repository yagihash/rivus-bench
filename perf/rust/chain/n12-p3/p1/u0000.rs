use crate::bench::{sink, source, sink_string, source_string};

pub fn c4(x: i64, y: i64) {
    sink(4, x);
    crate::p1::u0000::c5(x, y);
}

pub fn s_c4(x: &str, y: &str) {
    sink_string(4, x);
    crate::p1::u0000::s_c5(x, y);
}

pub fn c5(x: i64, y: i64) {
    sink(5, x);
    crate::p1::u0000::c6(x, y);
}

pub fn s_c5(x: &str, y: &str) {
    sink_string(5, x);
    crate::p1::u0000::s_c6(x, y);
}

pub fn c6(x: i64, y: i64) {
    sink(6, x);
    crate::p1::u0000::c7(x, y);
}

pub fn s_c6(x: &str, y: &str) {
    sink_string(6, x);
    crate::p1::u0000::s_c7(x, y);
}

pub fn c7(x: i64, y: i64) {
    sink(7, x);
    crate::p2::u0000::c8(x, y);
}

pub fn s_c7(x: &str, y: &str) {
    sink_string(7, x);
    crate::p2::u0000::s_c8(x, y);
}
