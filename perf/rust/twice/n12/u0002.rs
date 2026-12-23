use crate::bench::{sink, source, sink_string, source_string};
use crate::u0001::f9;
use crate::u0001::s_f9;

pub fn f10(s: i64) -> i64 {
    f9(f9(s))
}

pub fn s_f10(s: String) -> String {
    s_f9(s_f9(s))
}

pub fn f11(s: i64) -> i64 {
    f10(f10(s))
}

pub fn s_f11(s: String) -> String {
    s_f10(s_f10(s))
}

pub fn f12(s: i64) -> i64 {
    f11(f11(s))
}

pub fn u0() {
    sink(0, f12(source(0)));
    f12(source(1));
}

pub fn s_f12(s: String) -> String {
    s_f11(s_f11(s))
}

pub fn s_u0() {
    sink_string(0, &s_f12(source_string(0)));
    s_f12(source_string(1));
}
