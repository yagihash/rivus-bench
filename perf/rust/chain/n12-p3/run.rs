use crate::bench::{sink, source, sink_string, source_string};

pub const SOURCES_INT: i64 = 2;
pub const SOURCES_STRING: i64 = 2;

pub fn run_int() {
    crate::p0::u0000::c0(source(0), source(1));
}

pub fn run_string() {
    crate::p0::u0000::s_c0(&source_string(0), &source_string(1));
}
