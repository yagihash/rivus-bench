use crate::bench::{sink, source, sink_string, source_string};
use crate::wide::*;

pub fn u0() {
    let w = set_0(new_wide(), source(0));
    let w = hop0(w);
    sink(0, get_0(&w));
    sink(1, get_1(&w));
}

pub fn s_u0() {
    let w = s_set_0(s_new_wide(), source_string(0));
    let w = s_hop0(w);
    sink_string(0, &s_get_0(&w));
    sink_string(1, &s_get_1(&w));
}

pub fn u1() {
    let w = set_1(new_wide(), source(1));
    let w = hop0(w);
    sink(2, get_1(&w));
    sink(3, get_2(&w));
}

pub fn s_u1() {
    let w = s_set_1(s_new_wide(), source_string(1));
    let w = s_hop0(w);
    sink_string(2, &s_get_1(&w));
    sink_string(3, &s_get_2(&w));
}

pub fn u2() {
    let w = set_2(new_wide(), source(2));
    let w = hop0(w);
    sink(4, get_2(&w));
    sink(5, get_3(&w));
}

pub fn s_u2() {
    let w = s_set_2(s_new_wide(), source_string(2));
    let w = s_hop0(w);
    sink_string(4, &s_get_2(&w));
    sink_string(5, &s_get_3(&w));
}
