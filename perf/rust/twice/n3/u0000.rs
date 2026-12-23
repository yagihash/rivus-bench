use crate::bench::{sink, source, sink_string, source_string};

pub fn f0(s: i64) -> i64 {
    s
}

pub fn s_f0(s: String) -> String {
    s
}

pub fn f1(s: i64) -> i64 {
    f0(f0(s))
}

pub fn s_f1(s: String) -> String {
    s_f0(s_f0(s))
}

pub fn f2(s: i64) -> i64 {
    f1(f1(s))
}

pub fn s_f2(s: String) -> String {
    s_f1(s_f1(s))
}

pub fn f3(s: i64) -> i64 {
    f2(f2(s))
}

pub fn u0() {
    sink(0, f3(source(0)));
    f3(source(1));
}

pub fn s_f3(s: String) -> String {
    s_f2(s_f2(s))
}

pub fn s_u0() {
    sink_string(0, &s_f3(source_string(0)));
    s_f3(source_string(1));
}
