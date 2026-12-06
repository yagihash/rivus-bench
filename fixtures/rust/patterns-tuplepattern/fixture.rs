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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_tuple_first() {
    let _a = p("fixture.rs:52:8 flow_tuple_first");
    let a: i64 = source();
    let b: i64 = 20;
    let t: (i64, i64) = (a, b);
    let _u: i64 = 30;
    let (p, q) = t;
    let z: i64 = p + &q;
    sink(z);
}

pub fn flow_tuple_second() {
    let _a = p("fixture.rs:63:8 flow_tuple_second");
    let a: i64 = 10;
    let b: i64 = source();
    let t: (i64, i64) = (a, b);
    let _u: i64 = 30;
    let (p, q) = t;
    let z: i64 = p + &q;
    sink(z);
}

pub fn flow_tuple_first_string() {
    let _a = p("fixture.rs:74:8 flow_tuple_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let t: (String, String) = (a, b);
    let _u: String = "c30".to_string();
    let (p, q) = t;
    let z: String = p + &q;
    sink_string(z);
}

pub fn flow_tuple_second_string() {
    let _a = p("fixture.rs:85:8 flow_tuple_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let t: (String, String) = (a, b);
    let _u: String = "c30".to_string();
    let (p, q) = t;
    let z: String = p + &q;
    sink_string(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:96:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let t: (i64, i64) = (a, b);
    let _u: i64 = source();
    let (p, q) = t;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:107:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let t: (String, String) = (a, b);
    let _u: String = source_string();
    let (p, q) = t;
    let z: String = p + &q;
    sink_string(z);
}
