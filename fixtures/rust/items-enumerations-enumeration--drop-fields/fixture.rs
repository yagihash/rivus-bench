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

// Only the fields of the variant that the value has are dropped: a tuple variant in the order of its positions, a struct variant in
// the order of its declaration (not of the expression that made the value), and a unit variant has none.
enum E {
    Tuple(D, D),
    Fields { first: D, second: D },
    Unit,
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let first = D(11);
    let second = D(12);
    let _a = E::Tuple(first, second);
    let mut b = E::Unit;
    if d() {
        let first = D(21);
        let second = D(22);
        b = E::Fields { second, first };
    }
    t(2);
    drop(b);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_payload_first() {
    let _a = p("fixture.rs:43:8 flow_payload_first");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: source() };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn flow_payload_second() {
    let _a = p("fixture.rs:64:8 flow_payload_second");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: source() };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:85:8 ctrl_1");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) { sink(self.v); }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = source();
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}
