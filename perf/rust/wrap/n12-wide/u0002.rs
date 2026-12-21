use crate::bench::{sink, source, sink_string, source_string};
use crate::wide::*;
use crate::wrap::*;

pub fn h10(w: W0) {
    sink(10, get_11(&w));
}

pub fn u10() {
    build0(Box::new(h10))(set_10(new_wide(), source(10)));
}

pub fn s_h10(w: s_W0) {
    sink_string(10, &s_get_11(&w));
}

pub fn s_u10() {
    s_build0(Box::new(s_h10))(s_set_10(s_new_wide(), source_string(10)));
}

pub fn h11(w: W0) {
    let w = hop0(w);
    sink(11, get_11(&w));
}

pub fn u11() {
    cbuild0(Box::new(h11))(set_11(new_wide(), source(11)));
}

pub fn s_h11(w: s_W0) {
    let w = s_hop0(w);
    sink_string(11, &s_get_11(&w));
}

pub fn s_u11() {
    s_cbuild0(Box::new(s_h11))(s_set_11(s_new_wide(), source_string(11)));
}
