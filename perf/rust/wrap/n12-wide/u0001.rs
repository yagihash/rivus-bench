use crate::bench::{sink, source, sink_string, source_string};
use crate::wide::*;
use crate::wrap::*;

pub fn h5(w: W0) {
    let w = hop0(w);
    sink(5, get_5(&w));
}

pub fn u5() {
    cbuild0(Box::new(h5))(set_5(new_wide(), source(5)));
}

pub fn s_h5(w: s_W0) {
    let w = s_hop0(w);
    sink_string(5, &s_get_5(&w));
}

pub fn s_u5() {
    s_cbuild0(Box::new(s_h5))(s_set_5(s_new_wide(), source_string(5)));
}

pub fn h6(w: W0) {
    let w = hop0(w);
    sink(6, get_6(&w));
}

pub fn u6() {
    build0(Box::new(h6))(set_6(new_wide(), source(6)));
}

pub fn s_h6(w: s_W0) {
    let w = s_hop0(w);
    sink_string(6, &s_get_6(&w));
}

pub fn s_u6() {
    s_build0(Box::new(s_h6))(s_set_6(s_new_wide(), source_string(6)));
}

pub fn h7(w: W0) {
    sink(7, get_8(&w));
}

pub fn u7() {
    build0(Box::new(h7))(set_7(new_wide(), source(7)));
}

pub fn s_h7(w: s_W0) {
    sink_string(7, &s_get_8(&w));
}

pub fn s_u7() {
    s_build0(Box::new(s_h7))(s_set_7(s_new_wide(), source_string(7)));
}

pub fn h8(w: W0) {
    let w = hop0(w);
    sink(8, get_8(&w));
}

pub fn u8() {
    cbuild0(Box::new(h8))(set_8(new_wide(), source(8)));
}

pub fn s_h8(w: s_W0) {
    let w = s_hop0(w);
    sink_string(8, &s_get_8(&w));
}

pub fn s_u8() {
    s_cbuild0(Box::new(s_h8))(s_set_8(s_new_wide(), source_string(8)));
}

pub fn h9(w: W0) {
    let w = hop0(w);
    sink(9, get_9(&w));
}

pub fn u9() {
    build0(Box::new(h9))(set_9(new_wide(), source(9)));
}

pub fn s_h9(w: s_W0) {
    let w = s_hop0(w);
    sink_string(9, &s_get_9(&w));
}

pub fn s_u9() {
    s_build0(Box::new(s_h9))(s_set_9(s_new_wide(), source_string(9)));
}
