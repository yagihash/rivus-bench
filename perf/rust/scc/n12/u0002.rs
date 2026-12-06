use crate::bench::{sink, source, sink_string, source_string};

pub fn r10(x: i64, y: i64, n: i64) -> i64 {
    sink(10, x);
    if n > 0 { return crate::u0002::r11(x, y, n - 1); }
    x
}

pub fn s_r10(x: &str, y: &str, n: i64) -> String {
    sink_string(10, x);
    if n > 0 { return crate::u0002::s_r11(x, y, n - 1); }
    x.to_string()
}

pub fn r11(x: i64, y: i64, n: i64) -> i64 {
    sink(11, x);
    if n > 0 { return crate::u0000::r0(x, y, n - 1); }
    x
}

pub fn s_r11(x: &str, y: &str, n: i64) -> String {
    sink_string(11, x);
    if n > 0 { return crate::u0000::s_r0(x, y, n - 1); }
    x.to_string()
}
