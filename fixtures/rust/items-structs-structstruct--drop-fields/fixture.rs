use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

// The fields are dropped in the order of their declaration, whatever the order of the expression that made the value.
struct Pair {
    first: D,
    second: D,
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let second = D { id: 12 };
    let first = D { id: 11 };
    let _p = Pair { second, first };
    t(2);
    if d() {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_field_first() {
    let _a = p("fixture.rs:39:8 flow_field_first");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: source() };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_second() {
    let _a = p("fixture.rs:55:8 flow_field_second");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: source() };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:71:8 ctrl_1");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = source();
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}
