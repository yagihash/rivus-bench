use crate::rt::{d, p, t};

// A function of the fixture that is exported with a symbol name and declared again in an `extern` block: the call through the block ends
// at the function's own body, so it is seen like any call (a foreign function that is not Rust code has no probe and no edge).
#[unsafe(export_name = "twice")]
extern "C"
fn twice(x: i32) -> i32 {
    let _a = p("fixture.rs:7:4 twice");
    t(2);
    x * 2
}

mod ffi {
    unsafe extern "C" {
        // `safe` says that the declaration can be called without `unsafe`.
        pub safe fn twice(x: i32) -> i32;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = ffi::twice(x);
    t(100 + y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[unsafe(export_name = "fl_twice")]
extern "C"
fn fl_twice(x: i64) -> i64 {
    let _a = p("fixture.rs:38:4 fl_twice");
    x * 2
}

mod fl_ffi {
    unsafe extern "C" {
        pub safe fn fl_twice(x: i64) -> i64;
    }
}

pub fn flow_arg() {
    let _a = p("fixture.rs:49:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let r = fl_ffi::fl_twice(a);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:57:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let r = fl_ffi::fl_twice(a);
    sink(r);
}
