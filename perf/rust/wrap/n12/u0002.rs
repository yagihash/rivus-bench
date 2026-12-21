use crate::bench::{sink, source, sink_string, source_string};
use crate::wrap::*;

pub fn h10(_: i64) {
    sink(10, 1);
}

pub fn u10() {
    build0(Box::new(h10))(source(10));
}

pub fn s_h10(_: String) {
    sink_string(10, "a");
}

pub fn s_u10() {
    s_build0(Box::new(s_h10))(source_string(10));
}

pub fn h11(r: i64) {
    sink(11, r);
}

pub fn u11() {
    cbuild0(Box::new(h11))(source(11));
}

pub fn s_h11(r: String) {
    sink_string(11, &r);
}

pub fn s_u11() {
    s_cbuild0(Box::new(s_h11))(source_string(11));
}
