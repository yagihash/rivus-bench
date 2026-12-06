use crate::bench::{sink, source, sink_string, source_string};

pub const SOURCES_INT: i64 = 2;
pub const SOURCES_STRING: i64 = 2;

pub fn run_int() {
    sink(3, crate::u0000::r0(source(0), source(1), 3));
}

pub fn run_string() {
    sink_string(3, &crate::u0000::s_r0(&source_string(0), &source_string(1), 3));
}
