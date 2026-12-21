use crate::bench::{sink, source, sink_string, source_string};
use crate::wrap::*;

pub fn h5(r: i64) {
    sink(5, r);
}

pub fn u5() {
    cbuild0(Box::new(h5))(source(5));
}

pub fn s_h5(r: String) {
    sink_string(5, &r);
}

pub fn s_u5() {
    s_cbuild0(Box::new(s_h5))(source_string(5));
}

pub fn h6(r: i64) {
    sink(6, r);
}

pub fn u6() {
    build0(Box::new(h6))(source(6));
}

pub fn s_h6(r: String) {
    sink_string(6, &r);
}

pub fn s_u6() {
    s_build0(Box::new(s_h6))(source_string(6));
}

pub fn h7(_: i64) {
    sink(7, 1);
}

pub fn u7() {
    build0(Box::new(h7))(source(7));
}

pub fn s_h7(_: String) {
    sink_string(7, "a");
}

pub fn s_u7() {
    s_build0(Box::new(s_h7))(source_string(7));
}

pub fn h8(r: i64) {
    sink(8, r);
}

pub fn u8() {
    cbuild0(Box::new(h8))(source(8));
}

pub fn s_h8(r: String) {
    sink_string(8, &r);
}

pub fn s_u8() {
    s_cbuild0(Box::new(s_h8))(source_string(8));
}

pub fn h9(r: i64) {
    sink(9, r);
}

pub fn u9() {
    build0(Box::new(h9))(source(9));
}

pub fn s_h9(r: String) {
    sink_string(9, &r);
}

pub fn s_u9() {
    s_build0(Box::new(s_h9))(source_string(9));
}
