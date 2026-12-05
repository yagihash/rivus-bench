use crate::rt::{d, p, t};

// A `static mut` is read and written in `unsafe` code; the accesses copy the value (a reference to it is an error in edition 2024).
static mut COUNT: i32 = 0;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
    unsafe {
        COUNT += 1;
    }
    if d() {
        unsafe {
            COUNT += 10;
        }
    }
    t(100 + unsafe { COUNT });
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

static mut FL_S: i64 = 0;

pub fn flow_write_read() {
    let _a = p("fixture.rs:27:8 flow_write_read");
    let a: i64 = source();
    let u: i64 = 20;
    unsafe {
        FL_S = a;
    }
    let r = unsafe { FL_S };
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:38:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    unsafe {
        FL_S = a;
    }
    let r = unsafe { FL_S };
    sink(r);
}
