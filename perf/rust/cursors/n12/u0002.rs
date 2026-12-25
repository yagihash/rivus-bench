use crate::bench::{sink, sink_string};
use crate::cursors::*;

pub fn use10(c: &mut dyn Cursor) {
    c.advance();
    c.advance();
    sink(10, c.current());
}

pub fn s_use10(c: &mut dyn S_Cursor) {
    c.advance();
    c.advance();
    sink_string(10, &c.current());
}

pub fn use11(c: &mut dyn Cursor) {
    let mut acc = 0;
    while c.advance() {
        acc += c.current();
    }
    sink(11, acc);
}

pub fn s_use11(c: &mut dyn S_Cursor) {
    let mut acc = String::new();
    while c.advance() {
        acc += &c.current();
    }
    sink_string(11, &acc);
}
