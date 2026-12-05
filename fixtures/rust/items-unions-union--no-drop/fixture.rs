use crate::rt::{d, p, t};

use std::mem::ManuallyDrop;

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(self.0);
    }
}

// A union never drops its fields: a field with a destructor has to be a `ManuallyDrop`, and nothing calls its `drop` unless the code does.
// The old value is not dropped by an assignment either.
union U {
    n: u32,
    held: ManuallyDrop<D>,
}

pub fn fixture() {
    let _a = p("fixture.rs:22:8 fixture");
    t(1);
    let v = D(11);
    let mut u = U { held: ManuallyDrop::new(v) };
    if d() {
        u = U { n: 7 };
    }
    t(100 + unsafe { u.n } as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_manual_drop() {
    let _a = p("fixture.rs:38:8 flow_manual_drop");
    use std::cell::Cell;
    use std::mem::ManuallyDrop;
    struct Dr<'a> {
        v: i64,
        out: &'a Cell<i64>,
    }
    impl Drop for Dr<'_> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:47:12 drop");
            self.out.set(self.v);
        }
    }
    union U<'a> {
        n: i64,
        held: ManuallyDrop<Dr<'a>>,
    }
    let cell = Cell::new(0);
    let mut u = U { held: ManuallyDrop::new(Dr { v: source(), out: &cell }) };
    // A union never drops a field by itself: only this explicit call runs `drop`.
    let never = U { held: ManuallyDrop::new(Dr { v: 20, out: &cell }) };
    unsafe { ManuallyDrop::drop(&mut u.held); }
    sink(cell.get());
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:64:8 ctrl_1");
    use std::cell::Cell;
    use std::mem::ManuallyDrop;
    struct Dr<'a> {
        v: i64,
        out: &'a Cell<i64>,
    }
    impl Drop for Dr<'_> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:73:12 drop");
            self.out.set(self.v);
        }
    }
    union U<'a> {
        n: i64,
        held: ManuallyDrop<Dr<'a>>,
    }
    let cell = Cell::new(0);
    let mut u = U { held: ManuallyDrop::new(Dr { v: 10, out: &cell }) };
    // A union never drops a field by itself: only this explicit call runs `drop`.
    let never = U { held: ManuallyDrop::new(Dr { v: source(), out: &cell }) };
    unsafe { ManuallyDrop::drop(&mut u.held); }
    sink(cell.get());
}
