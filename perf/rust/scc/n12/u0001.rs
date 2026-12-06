use crate::bench::{sink, source, sink_string, source_string};

pub fn r5(x: i64, y: i64, n: i64) -> i64 {
    sink(5, x);
    if n > 0 { return crate::u0001::r6(x, y, n - 1); }
    x
}

pub fn s_r5(x: &str, y: &str, n: i64) -> String {
    sink_string(5, x);
    if n > 0 { return crate::u0001::s_r6(x, y, n - 1); }
    x.to_string()
}

pub fn r6(x: i64, y: i64, n: i64) -> i64 {
    sink(6, x);
    if n > 0 { return crate::u0001::r7(x, y, n - 1); }
    x
}

pub fn s_r6(x: &str, y: &str, n: i64) -> String {
    sink_string(6, x);
    if n > 0 { return crate::u0001::s_r7(x, y, n - 1); }
    x.to_string()
}

pub fn r7(x: i64, y: i64, n: i64) -> i64 {
    sink(7, x);
    if n > 0 { return crate::u0001::r8(x, y, n - 1); }
    x
}

pub fn s_r7(x: &str, y: &str, n: i64) -> String {
    sink_string(7, x);
    if n > 0 { return crate::u0001::s_r8(x, y, n - 1); }
    x.to_string()
}

pub fn r8(x: i64, y: i64, n: i64) -> i64 {
    sink(8, x);
    if n > 0 { return crate::u0001::r9(x, y, n - 1); }
    x
}

pub fn s_r8(x: &str, y: &str, n: i64) -> String {
    sink_string(8, x);
    if n > 0 { return crate::u0001::s_r9(x, y, n - 1); }
    x.to_string()
}

pub fn r9(x: i64, y: i64, n: i64) -> i64 {
    sink(9, x);
    if n > 0 { return crate::u0002::r10(x, y, n - 1); }
    x
}

pub fn s_r9(x: &str, y: &str, n: i64) -> String {
    sink_string(9, x);
    if n > 0 { return crate::u0002::s_r10(x, y, n - 1); }
    x.to_string()
}
