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
    let mut v = Vec::new();
    if d() {
        v.push(1);
    }
    if d() {
        v.push(2);
    }
    // The length of the slice decides the arm.
    match v.as_slice() {
        [] => {
            t(2);
        }
        [x] => {
            t(3);
        }
        [first, .., last] => {
            t(4);
        }
    }
    // An array pattern of its own length cannot fail, and moves the elements out of the array.
    let arr = [Noisy { n: 1 }, Noisy { n: 2 }];
    let [a, b] = arr;
    t(5);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_slice_first() {
    let _a = p("fixture.rs:48:8 flow_slice_first");
    let arr: [i64; 2] = [source(), 20];
    let _u: i64 = 30;
    let [p, q] = arr;
    sink(p + q);
}

pub fn flow_slice_second() {
    let _a = p("fixture.rs:56:8 flow_slice_second");
    let arr: [i64; 2] = [10, source()];
    let _u: i64 = 30;
    let [p, q] = arr;
    sink(p + q);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:64:8 ctrl_1");
    let arr: [i64; 2] = [10, 20];
    let _u: i64 = source();
    let [p, q] = arr;
    sink(p + q);
}
