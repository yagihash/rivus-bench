use crate::rt::{d, p, t};

// All the qualifiers that a function of the fixture can have together, `unsafe extern "C" fn`.
unsafe extern "C"
fn read(ptr: *const i32) -> i32 {
    let _a = p("fixture.rs:5:4 read");
    t(2);
    unsafe { *ptr }
}

pub fn fixture() {
    let _a = p("fixture.rs:11:8 fixture");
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

pub fn flow_unsafe_extern_fn() {
    let _a = p("fixture.rs:27:8 flow_unsafe_extern_fn");
    let x: i32 = source() as i32;
    let w: i32 = 20 as i32;
    let v = unsafe { read(&x) };
    sink(v as i64);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:35:8 ctrl_1");
    let x: i32 = 10 as i32;
    let w: i32 = source() as i32;
    let v = unsafe { read(&x) };
    sink(v as i64);
}
