use crate::bench::{sink, source, sink_string, source_string};

pub fn u0() {
    sink(0, biglib::pass0(source(0)));
}

pub fn s_u0() {
    sink_string(0, &biglib::s_pass0(source_string(0)));
}

pub fn u1() {
    sink(1, biglib::store1(source(1)));
}

pub fn s_u1() {
    sink_string(1, &biglib::s_store1(source_string(1)));
}
