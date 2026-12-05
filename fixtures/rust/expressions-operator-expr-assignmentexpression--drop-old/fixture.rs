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

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_drop_old() {
    let _a = p("fixture.rs:50:8 flow_drop_old");
    use std::cell::Cell;
    struct Dr<'a> {
        v: i64,
        out: &'a Cell<i64>,
    }
    impl Drop for Dr<'_> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:58:12 drop");
            self.out.set(self.v);
        }
    }
    let cell = Cell::new(0);
    let mut a = Dr { v: source(), out: &cell };
    let seen = a.v;
    // `=` drops the old value at once; the new one is dropped at the end of the function, after the sink.
    a = Dr { v: 20, out: &cell };
    let kept = a.v;
    sink(cell.get());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:72:8 ctrl_1");
    use std::cell::Cell;
    struct Dr<'a> {
        v: i64,
        out: &'a Cell<i64>,
    }
    impl Drop for Dr<'_> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:80:12 drop");
            self.out.set(self.v);
        }
    }
    let cell = Cell::new(0);
    let mut a = Dr { v: 10, out: &cell };
    let seen = a.v;
    // `=` drops the old value at once; the new one is dropped at the end of the function, after the sink.
    a = Dr { v: source(), out: &cell };
    let kept = a.v;
    sink(cell.get());
}
