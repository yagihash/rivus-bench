use crate::bench::{sink, sink_string};
use crate::cursors::*;

pub fn use0(c: &mut dyn Cursor) {
    c.advance();
    sink(0, c.current());
}

pub fn s_use0(c: &mut dyn S_Cursor) {
    c.advance();
    sink_string(0, &c.current());
}

pub fn use1(c: &mut dyn Cursor) {
    c.advance();
    c.advance();
    sink(1, c.current());
}

pub fn s_use1(c: &mut dyn S_Cursor) {
    c.advance();
    c.advance();
    sink_string(1, &c.current());
}

pub fn use2(c: &mut dyn Cursor) {
    let mut acc = 0;
    while c.advance() {
        acc += c.current();
    }
    sink(2, acc);
}

pub fn s_use2(c: &mut dyn S_Cursor) {
    let mut acc = String::new();
    while c.advance() {
        acc += &c.current();
    }
    sink_string(2, &acc);
}

pub fn use3(c: &mut dyn Cursor) {
    c.advance();
    sink(3, c.current());
}

pub fn s_use3(c: &mut dyn S_Cursor) {
    c.advance();
    sink_string(3, &c.current());
}

pub fn use4(c: &mut dyn Cursor) {
    c.advance();
    c.advance();
    sink(4, c.current());
}

pub fn s_use4(c: &mut dyn S_Cursor) {
    c.advance();
    c.advance();
    sink_string(4, &c.current());
}
