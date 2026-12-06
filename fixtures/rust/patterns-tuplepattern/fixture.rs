use crate::rt::{d, p, t};

// A type with a Drop of the fixture: the call of its drop shows when a value goes out of scope, and so whether a pattern moved it.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(20);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut a = 0;
    let mut b = 0;
    if d() {
        a = 1;
    }
    if d() {
        b = 1;
    }
    // A tuple pattern is refutable when an element is: each arm names the elements it needs.
    match (a, b) {
        (0, 0) => {
            t(2);
        }
        (0, _) => {
            t(3);
        }
        (_, 0) => {
            t(4);
        }
        _ => {
            t(5);
        }
    }
    // An irrefutable tuple pattern takes the elements apart: `x` moves out of the tuple.
    let pair = (Noisy { n: 1 }, 7);
    let (x, count) = pair;
    t(6);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_tuple_first() {
    let _a = p("fixture.rs:52:8 flow_tuple_first");
    let t: (i64, i64) = (source(), 20);
    let _u: i64 = 30;
    let (p, q) = t;
    sink(p + q);
}

pub fn flow_tuple_second() {
    let _a = p("fixture.rs:60:8 flow_tuple_second");
    let t: (i64, i64) = (10, source());
    let _u: i64 = 30;
    let (p, q) = t;
    sink(p + q);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:68:8 ctrl_1");
    let t: (i64, i64) = (10, 20);
    let _u: i64 = source();
    let (p, q) = t;
    sink(p + q);
}
