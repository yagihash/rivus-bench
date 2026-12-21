use crate::bench::{sink, source, sink_string, source_string};
use crate::wide::*;

pub fn u0() {
    let v = source(0);
    let w = set_0(new_wide(), v);
    let w = set_1(w, v);
    let w = set_2(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(0, get_0(&w));
    sink(1, get_3(&w));
}

pub fn s_u0() {
    let v = source_string(0);
    let w = s_set_0(s_new_wide(), v.clone());
    let w = s_set_1(w, v.clone());
    let w = s_set_2(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(0, &s_get_0(&w));
    sink_string(1, &s_get_3(&w));
}

pub fn u1() {
    let v = source(1);
    let w = set_1(new_wide(), v);
    let w = set_2(w, v);
    let w = set_3(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(2, get_1(&w));
    sink(3, get_4(&w));
}

pub fn s_u1() {
    let v = source_string(1);
    let w = s_set_1(s_new_wide(), v.clone());
    let w = s_set_2(w, v.clone());
    let w = s_set_3(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(2, &s_get_1(&w));
    sink_string(3, &s_get_4(&w));
}

pub fn u2() {
    let v = source(2);
    let w = set_2(new_wide(), v);
    let w = set_3(w, v);
    let w = set_4(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(4, get_2(&w));
    sink(5, get_5(&w));
}

pub fn s_u2() {
    let v = source_string(2);
    let w = s_set_2(s_new_wide(), v.clone());
    let w = s_set_3(w, v.clone());
    let w = s_set_4(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(4, &s_get_2(&w));
    sink_string(5, &s_get_5(&w));
}

pub fn u3() {
    let v = source(3);
    let w = set_3(new_wide(), v);
    let w = set_4(w, v);
    let w = set_5(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(6, get_3(&w));
    sink(7, get_6(&w));
}

pub fn s_u3() {
    let v = source_string(3);
    let w = s_set_3(s_new_wide(), v.clone());
    let w = s_set_4(w, v.clone());
    let w = s_set_5(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(6, &s_get_3(&w));
    sink_string(7, &s_get_6(&w));
}

pub fn u4() {
    let v = source(4);
    let w = set_4(new_wide(), v);
    let w = set_5(w, v);
    let w = set_6(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(8, get_4(&w));
    sink(9, get_7(&w));
}

pub fn s_u4() {
    let v = source_string(4);
    let w = s_set_4(s_new_wide(), v.clone());
    let w = s_set_5(w, v.clone());
    let w = s_set_6(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(8, &s_get_4(&w));
    sink_string(9, &s_get_7(&w));
}
