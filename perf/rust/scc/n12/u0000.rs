use crate::bench::{sink, source, sink_string, source_string};

pub fn r0(x: i64, y: i64, n: i64) -> i64 {
    sink(0, x);
    if n > 0 { return crate::u0000::r1(x, y, n - 1); }
    x
}

pub fn s_r0(x: &str, y: &str, n: i64) -> String {
    sink_string(0, x);
    if n > 0 { return crate::u0000::s_r1(x, y, n - 1); }
    x.to_string()
}

pub fn r1(x: i64, y: i64, n: i64) -> i64 {
    sink(1, x);
    if n > 0 { return crate::u0000::r2(x, y, n - 1); }
    x
}

pub fn s_r1(x: &str, y: &str, n: i64) -> String {
    sink_string(1, x);
    if n > 0 { return crate::u0000::s_r2(x, y, n - 1); }
    x.to_string()
}

pub fn r2(x: i64, y: i64, n: i64) -> i64 {
    sink(2, x);
    if n > 0 { return crate::u0000::r3(x, y, n - 1); }
    x
}

pub fn s_r2(x: &str, y: &str, n: i64) -> String {
    sink_string(2, x);
    if n > 0 { return crate::u0000::s_r3(x, y, n - 1); }
    x.to_string()
}

pub fn r3(x: i64, y: i64, n: i64) -> i64 {
    sink(3, x);
    if n > 0 { return crate::u0000::r4(x, y, n - 1); }
    x
}

pub fn s_r3(x: &str, y: &str, n: i64) -> String {
    sink_string(3, x);
    if n > 0 { return crate::u0000::s_r4(x, y, n - 1); }
    x.to_string()
}

pub fn r4(x: i64, y: i64, n: i64) -> i64 {
    sink(4, x);
    if n > 0 { return crate::u0001::r5(x, y, n - 1); }
    x
}

pub fn s_r4(x: &str, y: &str, n: i64) -> String {
    sink_string(4, x);
    if n > 0 { return crate::u0001::s_r5(x, y, n - 1); }
    x.to_string()
}
