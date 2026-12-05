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

// The elements of a tuple are dropped in the order of their position, whatever the order they were made in; `()` has nothing to drop.
pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let first = D(11);
    let second = D(12);
    let _u: () = ();
    let _t: (D, D) = (first, second);
    t(2);
    if d() {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_elem_first() {
    let _a = p("fixture.rs:33:8 flow_elem_first");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    let u: i64 = 30;
    let x = FlD { v: source() };
    let y = FlD { v: 20 };
    let tup = (x, y);
}

pub fn flow_elem_second() {
    let _a = p("fixture.rs:45:8 flow_elem_second");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: source() };
    let tup = (x, y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:57:8 ctrl_1");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    let u: i64 = source();
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let tup = (x, y);
}
