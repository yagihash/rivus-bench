use crate::bench::{sink, source, sink_string, source_string};

pub fn c10(x: i64, y: i64) {
    sink(10, x);
    crate::u0002::c11(x, y);
}

pub fn s_c10(x: &str, y: &str) {
    sink_string(10, x);
    crate::u0002::s_c11(x, y);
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
