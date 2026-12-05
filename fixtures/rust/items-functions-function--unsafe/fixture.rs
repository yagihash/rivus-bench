use crate::rt::{d, p, t};

// An `unsafe fn` is called from an `unsafe` block; its own body needs a block for the unsafe operation (edition 2024).
unsafe fn read(ptr: *const i32) -> i32 {
    let _a = p("fixture.rs:4:11 read");
    t(2);
    unsafe { *ptr }
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let v = unsafe { read(&x) };
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

unsafe fn fl_id(a: i64) -> i64 { a }

pub fn flow_arg() {
    let _a = p("fixture.rs:28:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let r = unsafe { fl_id(a) };
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:36:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let r = unsafe { fl_id(a) };
    sink(r);
}
