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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_slice_first() {
    let _a = p("fixture.rs:48:8 flow_slice_first");
    let a: i64 = source();
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let _u: i64 = 30;
    let [p, q] = arr;
    let z: i64 = p + &q;
    sink(z);
}

pub fn flow_slice_second() {
    let _a = p("fixture.rs:59:8 flow_slice_second");
    let a: i64 = 10;
    let b: i64 = source();
    let arr: [i64; 2] = [a, b];
    let _u: i64 = 30;
    let [p, q] = arr;
    let z: i64 = p + &q;
    sink(z);
}

pub fn flow_slice_first_string() {
    let _a = p("fixture.rs:70:8 flow_slice_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let _u: String = "c30".to_string();
    let [p, q] = arr;
    let z: String = p + &q;
    sink_string(z);
}

pub fn flow_slice_second_string() {
    let _a = p("fixture.rs:81:8 flow_slice_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let arr: [String; 2] = [a, b];
    let _u: String = "c30".to_string();
    let [p, q] = arr;
    let z: String = p + &q;
    sink_string(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:92:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let _u: i64 = source();
    let [p, q] = arr;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:103:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let _u: String = source_string();
    let [p, q] = arr;
    let z: String = p + &q;
    sink_string(z);
}
