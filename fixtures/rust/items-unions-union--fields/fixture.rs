use crate::rt::{d, p, t};
use std::mem::ManuallyDrop;

// The fields of a union share their memory: the bits written through `f` are read through `i`.
union U {
    i: u32,
    f: f32,
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut u = U { f: 1.0 };
    if d() {
        u = U { f: 2.0 };
    }
    t(unsafe { u.i } as i32 >> 23);
    t(9);
}
