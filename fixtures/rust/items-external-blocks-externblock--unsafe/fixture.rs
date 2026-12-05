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
        // An item of the block is `unsafe` unless it says `safe`: the call needs an `unsafe` block.
        pub unsafe fn twice(x: i32) -> i32;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = unsafe { ffi::twice(x) };
    t(100 + y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_extern_unsafe_call() {
    let _a = p("fixture.rs:36:8 flow_extern_unsafe_call");
    let a: i32 = source() as i32;
    let b: i32 = 20 as i32;
    let y = unsafe { ffi::twice(a) };
    sink(y as i64);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:44:8 ctrl_1");
    let a: i32 = 10 as i32;
    let b: i32 = source() as i32;
    let y = unsafe { ffi::twice(a) };
    sink(y as i64);
}
