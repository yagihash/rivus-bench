use crate::bench::{sink, source, sink_string, source_string};
use crate::wrap::*;

pub fn h0(r: i64) {
    sink(0, r);
}

pub fn u0() {
    build0(Box::new(h0))(source(0));
}

pub fn s_h0(r: String) {
    sink_string(0, &r);
}

pub fn s_u0() {
    s_build0(Box::new(s_h0))(source_string(0));
}

pub fn h1(_: i64) {
    sink(1, 1);
}

pub fn u1() {
    build0(Box::new(h1))(source(1));
}

pub fn s_h1(_: String) {
    sink_string(1, "a");
}

pub fn s_u1() {
    s_build0(Box::new(s_h1))(source_string(1));
}

pub fn h2(r: i64) {
    sink(2, r);
}

pub fn u2() {
    cbuild0(Box::new(h2))(source(2));
}

pub fn s_h2(r: String) {
    sink_string(2, &r);
}

pub fn s_u2() {
    s_cbuild0(Box::new(s_h2))(source_string(2));
}

pub fn h3(r: i64) {
    sink(3, r);
}

pub fn u3() {
    build0(Box::new(h3))(source(3));
}

pub fn s_h3(r: String) {
    sink_string(3, &r);
}

pub fn s_u3() {
    s_build0(Box::new(s_h3))(source_string(3));
}

pub fn h4(_: i64) {
    sink(4, 1);
}

pub fn u4() {
    build0(Box::new(h4))(source(4));
}

pub fn s_h4(_: String) {
    sink_string(4, "a");
}

pub fn s_u4() {
    s_build0(Box::new(s_h4))(source_string(4));
}
