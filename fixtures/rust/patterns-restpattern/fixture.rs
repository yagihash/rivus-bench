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
    // `..` stands for the fields that the pattern does not name: only `first` moves out of the tuple.
    let three = (Noisy { n: 1 }, Noisy { n: 2 }, 3);
    let (first, ..) = three;
    t(2);
    let arr = [Noisy { n: 4 }, Noisy { n: 5 }, Noisy { n: 6 }];
    let [head, ..] = arr;
    t(3);
    // `..` in a refutable pattern: the first element decides the arm.
    let mut a = 0;
    if d() {
        a = 1;
    }
    match (a, 7, 8) {
        (0, ..) => {
            t(4);
        }
        (_, ..) => {
            t(5);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_rest_first() {
    let _a = p("fixture.rs:45:8 flow_rest_first");
    let a: i64 = source();
    let b: i64 = 20;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn flow_rest_last() {
    let _a = p("fixture.rs:56:8 flow_rest_last");
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = source();
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn flow_rest_first_string() {
    let _a = p("fixture.rs:67:8 flow_rest_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn flow_rest_last_string() {
    let _a = p("fixture.rs:78:8 flow_rest_last_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = source_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:89:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = source();
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:100:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let c: String = "c30".to_string();
    let arr: [String; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: String = first + &last;
    sink_string(z);
}
