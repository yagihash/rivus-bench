use crate::bench::{sink, sink_string};
use crate::cursors::*;

pub fn use5(c: &mut dyn Cursor) {
    let mut acc = 0;
    while c.advance() {
        acc += c.current();
    }
    sink(5, acc);
}

pub fn s_use5(c: &mut dyn S_Cursor) {
    let mut acc = String::new();
    while c.advance() {
        acc += &c.current();
    }
    sink_string(5, &acc);
}

pub fn use6(c: &mut dyn Cursor) {
    c.advance();
    sink(6, c.current());
}

pub fn s_use6(c: &mut dyn S_Cursor) {
    c.advance();
    sink_string(6, &c.current());
}

pub fn use7(c: &mut dyn Cursor) {
    c.advance();
    c.advance();
    sink(7, c.current());
}

pub fn s_use7(c: &mut dyn S_Cursor) {
    c.advance();
    c.advance();
    sink_string(7, &c.current());
}

pub fn use8(c: &mut dyn Cursor) {
    let mut acc = 0;
    while c.advance() {
        acc += c.current();
    }
    sink(8, acc);
}

pub fn s_use8(c: &mut dyn S_Cursor) {
    let mut acc = String::new();
    while c.advance() {
        acc += &c.current();
    }
    sink_string(8, &acc);
}

pub fn use9(c: &mut dyn Cursor) {
    c.advance();
    sink(9, c.current());
}

pub fn s_use9(c: &mut dyn S_Cursor) {
    c.advance();
    sink_string(9, &c.current());
}
