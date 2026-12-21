use crate::bench::{sink, source, sink_string, source_string};
use crate::wide::*;
use crate::wrap::*;

pub fn h0(w: W0) {
    let w = hop0(w);
    sink(0, get_0(&w));
}

pub fn u0() {
    build0(Box::new(h0))(set_0(new_wide(), source(0)));
}

pub fn s_h0(w: s_W0) {
    let w = s_hop0(w);
    sink_string(0, &s_get_0(&w));
}

pub fn s_u0() {
    s_build0(Box::new(s_h0))(s_set_0(s_new_wide(), source_string(0)));
}

pub fn h1(w: W0) {
    sink(1, get_2(&w));
}

pub fn u1() {
    build0(Box::new(h1))(set_1(new_wide(), source(1)));
}

pub fn s_h1(w: s_W0) {
    sink_string(1, &s_get_2(&w));
}

pub fn s_u1() {
    s_build0(Box::new(s_h1))(s_set_1(s_new_wide(), source_string(1)));
}

pub fn h2(w: W0) {
    let w = hop0(w);
    sink(2, get_2(&w));
}

pub fn u2() {
    cbuild0(Box::new(h2))(set_2(new_wide(), source(2)));
}

pub fn s_h2(w: s_W0) {
    let w = s_hop0(w);
    sink_string(2, &s_get_2(&w));
}

pub fn s_u2() {
    s_cbuild0(Box::new(s_h2))(s_set_2(s_new_wide(), source_string(2)));
}

pub fn h3(w: W0) {
    let w = hop0(w);
    sink(3, get_3(&w));
}

pub fn u3() {
    build0(Box::new(h3))(set_3(new_wide(), source(3)));
}

pub fn s_h3(w: s_W0) {
    let w = s_hop0(w);
    sink_string(3, &s_get_3(&w));
}

pub fn s_u3() {
    s_build0(Box::new(s_h3))(s_set_3(s_new_wide(), source_string(3)));
}

pub fn h4(w: W0) {
    sink(4, get_5(&w));
}

pub fn u4() {
    build0(Box::new(h4))(set_4(new_wide(), source(4)));
}

pub fn s_h4(w: s_W0) {
    sink_string(4, &s_get_5(&w));
}

pub fn s_u4() {
    s_build0(Box::new(s_h4))(s_set_4(s_new_wide(), source_string(4)));
}
