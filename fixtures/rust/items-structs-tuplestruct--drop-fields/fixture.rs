use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:8:8 drop");
        t(self.0);
    }
}

// The fields of a tuple struct are dropped in the order of their position, whatever the order of the expression that made the value.
struct Pair(D, D);

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let second = D(12);
    let first = D(11);
    let _p = Pair(first, second);
    t(2);
    if d() {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_field_first() {
    let _a = p("fixture.rs:34:8 flow_field_first");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:38:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: source() };
    let pair = FlPair(y, x);
}

pub fn flow_field_second() {
    let _a = p("fixture.rs:51:8 flow_field_second");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:55:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: source() };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_string() {
    let _a = p("fixture.rs:68:8 flow_field_first_string");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:72:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: source_string() };
    let pair = FlPair(y, x);
}

pub fn flow_field_second_string() {
    let _a = p("fixture.rs:85:8 flow_field_second_string");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:89:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: source_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:102:8 ctrl_1");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:106:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = source();
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:119:8 ctrl_2");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:123:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = source_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}
