use crate::bench::{sink, source, sink_string, source_string};
use crate::wide::*;

pub fn u10() {
    let w = set_10(new_wide(), source(10));
    let w = hop0(w);
    sink(20, get_10(&w));
    sink(21, get_11(&w));
}

pub fn s_u10() {
    let w = s_set_10(s_new_wide(), source_string(10));
    let w = s_hop0(w);
    sink_string(20, &s_get_10(&w));
    sink_string(21, &s_get_11(&w));
}

pub fn u11() {
    let w = set_11(new_wide(), source(11));
    let w = hop0(w);
    sink(22, get_11(&w));
    sink(23, get_12(&w));
}

pub fn s_u11() {
    let w = s_set_11(s_new_wide(), source_string(11));
    let w = s_hop0(w);
    sink_string(22, &s_get_11(&w));
    sink_string(23, &s_get_12(&w));
}
