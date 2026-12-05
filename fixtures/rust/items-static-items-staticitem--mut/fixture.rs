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

pub fn flow_static_store() {
    let _a = p("fixture.rs:25:8 flow_static_store");
    static mut COUNT: i64 = 0;
    let u: i64 = 30;
    unsafe { COUNT = source(); }
    unsafe { COUNT += 20; }
    let v = unsafe { COUNT };
    sink(v);
}

pub fn flow_static_op_assign() {
    let _a = p("fixture.rs:35:8 flow_static_op_assign");
    static mut COUNT: i64 = 0;
    let u: i64 = 30;
    unsafe { COUNT = 10; }
    unsafe { COUNT += source(); }
    let v = unsafe { COUNT };
    sink(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:45:8 ctrl_1");
    static mut COUNT: i64 = 0;
    let u: i64 = source();
    unsafe { COUNT = 10; }
    unsafe { COUNT += 20; }
    let v = unsafe { COUNT };
    sink(v);
}
