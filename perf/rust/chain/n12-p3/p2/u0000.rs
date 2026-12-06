use crate::bench::{sink, source, sink_string, source_string};

pub fn c8(x: i64, y: i64) {
    sink(8, x);
    crate::p2::u0000::c9(x, y);
}

pub fn s_c8(x: &str, y: &str) {
    sink_string(8, x);
    crate::p2::u0000::s_c9(x, y);
}

pub fn c9(x: i64, y: i64) {
    sink(9, x);
    crate::p2::u0000::c10(x, y);
}

pub fn s_c9(x: &str, y: &str) {
    sink_string(9, x);
    crate::p2::u0000::s_c10(x, y);
}

pub fn c10(x: i64, y: i64) {
    sink(10, x);
    crate::p2::u0000::c11(x, y);
}

pub fn s_c10(x: &str, y: &str) {
    sink_string(10, x);
    crate::p2::u0000::s_c11(x, y);
}

pub fn c11(x: i64, y: i64) {
    sink(11, x);
    sink(12, y);
    let z = if x >= 0 { 1 } else { 0 };
    sink(13, z);
}

pub fn s_c11(x: &str, y: &str) {
    sink_string(11, x);
    sink_string(12, y);
    let z = if x.len() > 5 { "a" } else { "" };
    sink_string(13, z);
}
