use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`: the call of `drop` is made by the compiler when the value goes out
// of scope. The mark in `drop` is the one the value is made with, so the marks of the run give the order of the drops.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let x = D { id: 11 };
    if d() {
        let _b = D { id: 12 };
        t(2);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_drop_field() {
    let _a = p("fixture.rs:31:8 flow_drop_field");
    use std::cell::Cell;
    // `drop` runs at the end of the owner's scope; what it writes reaches only what is still alive (the cell).
    struct Dr<'a> {
        v: i64,
        out: &'a Cell<i64>,
    }
    impl Drop for Dr<'_> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:40:12 drop");
            self.out.set(self.v);
        }
    }
    let cell = Cell::new(0);
    {
        let _x = Dr { v: source(), out: &cell };
        let y = Dr { v: 20, out: &cell };
        // A forgotten value is never dropped.
        std::mem::forget(y);
    }
    sink(cell.get());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:55:8 ctrl_1");
    use std::cell::Cell;
    // `drop` runs at the end of the owner's scope; what it writes reaches only what is still alive (the cell).
    struct Dr<'a> {
        v: i64,
        out: &'a Cell<i64>,
    }
    impl Drop for Dr<'_> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:64:12 drop");
            self.out.set(self.v);
        }
    }
    let cell = Cell::new(0);
    {
        let _x = Dr { v: 10, out: &cell };
        let y = Dr { v: source(), out: &cell };
        // A forgotten value is never dropped.
        std::mem::forget(y);
    }
    sink(cell.get());
}
