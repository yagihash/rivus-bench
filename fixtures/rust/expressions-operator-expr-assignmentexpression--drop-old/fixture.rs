use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`: the mark in `drop` is the id of the value that is dropped.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.id);
    }
}

struct S {
    f: D,
}

fn consume(_v: D) {
    let _a = p("fixture.rs:19:4 consume");
    t(5);
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut a = D { id: 11 };
    t(a.id);
    // `=` drops the old value of the place, after the right operand was evaluated.
    a = D { id: 12 };
    t(a.id);
    let mut b = D { id: 13 };
    if d() {
        consume(b);
        t(2);
    }
    // The old value is dropped only if it was not moved away.
    b = D { id: 14 };
    t(b.id);
    let mut s = S { f: D { id: 15 } };
    s.f = D { id: 16 };
    t(s.f.id);
    t(9);
}
