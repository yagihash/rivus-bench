use crate::bench::{sink, source, sink_string, source_string};

pub fn c5(x: i64, y: i64) {
    sink(5, x);
    crate::u0001::c6(x, y);
}

pub fn s_c5(x: &str, y: &str) {
    sink_string(5, x);
    crate::u0001::s_c6(x, y);
}

pub fn c6(x: i64, y: i64) {
    sink(6, x);
    crate::u0001::c7(x, y);
}

pub fn s_c6(x: &str, y: &str) {
    sink_string(6, x);
    crate::u0001::s_c7(x, y);
}

pub fn c7(x: i64, y: i64) {
    sink(7, x);
    crate::u0001::c8(x, y);
}

pub fn s_c7(x: &str, y: &str) {
    sink_string(7, x);
    crate::u0001::s_c8(x, y);
}

pub fn c8(x: i64, y: i64) {
    sink(8, x);
    crate::u0001::c9(x, y);
}

pub fn s_c8(x: &str, y: &str) {
    sink_string(8, x);
    crate::u0001::s_c9(x, y);
}

pub fn c9(x: i64, y: i64) {
    sink(9, x);
    crate::u0002::c10(x, y);
}

pub fn s_c9(x: &str, y: &str) {
    sink_string(9, x);
    crate::u0002::s_c10(x, y);
}
