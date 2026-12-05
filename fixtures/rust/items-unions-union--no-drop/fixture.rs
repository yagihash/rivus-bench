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
