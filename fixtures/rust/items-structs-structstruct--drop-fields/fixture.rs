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
