use crate::bench::{sink, source, sink_string, source_string};
use crate::wide::*;

pub fn u5() {
    let v = source(5);
    let w = set_5(new_wide(), v);
    let w = set_6(w, v);
    let w = set_7(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(10, get_5(&w));
    sink(11, get_8(&w));
}

pub fn s_u5() {
    let v = source_string(5);
    let w = s_set_5(s_new_wide(), v.clone());
    let w = s_set_6(w, v.clone());
    let w = s_set_7(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(10, &s_get_5(&w));
    sink_string(11, &s_get_8(&w));
}

pub fn u6() {
    let v = source(6);
    let w = set_6(new_wide(), v);
    let w = set_7(w, v);
    let w = set_8(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(12, get_6(&w));
    sink(13, get_9(&w));
}

pub fn s_u6() {
    let v = source_string(6);
    let w = s_set_6(s_new_wide(), v.clone());
    let w = s_set_7(w, v.clone());
    let w = s_set_8(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(12, &s_get_6(&w));
    sink_string(13, &s_get_9(&w));
}

pub fn u7() {
    let v = source(7);
    let w = set_7(new_wide(), v);
    let w = set_8(w, v);
    let w = set_9(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(14, get_7(&w));
    sink(15, get_10(&w));
}

pub fn s_u7() {
    let v = source_string(7);
    let w = s_set_7(s_new_wide(), v.clone());
    let w = s_set_8(w, v.clone());
    let w = s_set_9(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(14, &s_get_7(&w));
    sink_string(15, &s_get_10(&w));
}

pub fn u8() {
    let v = source(8);
    let w = set_8(new_wide(), v);
    let w = set_9(w, v);
    let w = set_10(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(16, get_8(&w));
    sink(17, get_11(&w));
}

pub fn s_u8() {
    let v = source_string(8);
    let w = s_set_8(s_new_wide(), v.clone());
    let w = s_set_9(w, v.clone());
    let w = s_set_10(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(16, &s_get_8(&w));
    sink_string(17, &s_get_11(&w));
}

pub fn u9() {
    let v = source(9);
    let w = set_9(new_wide(), v);
    let w = set_10(w, v);
    let w = set_11(w, v);
    let w = rebuild0(w);
    let w = hop0(w);
    sink(18, get_9(&w));
    sink(19, get_12(&w));
}

pub fn s_u9() {
    let v = source_string(9);
    let w = s_set_9(s_new_wide(), v.clone());
    let w = s_set_10(w, v.clone());
    let w = s_set_11(w, v.clone());
    let w = s_rebuild0(w);
    let w = s_hop0(w);
    sink_string(18, &s_get_9(&w));
    sink_string(19, &s_get_12(&w));
}
