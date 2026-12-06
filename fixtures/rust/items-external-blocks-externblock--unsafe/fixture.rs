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

use crate::rt::{sink, sink_string, source, source_string};

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_id")]
extern "C"
fn flow_arg_id(x: i64) -> i64 {
    let _a = p("fixture.rs:39:4 flow_arg_id");
    x
}

mod flow_arg_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_id(x: i64) -> i64;
    }
}

pub fn flow_arg() {
    let _a = p("fixture.rs:51:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let r = unsafe { flow_arg_ffi::flow_arg_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_id")]
extern "C"
fn flow_arg_string_id(x: String) -> String {
    let _a = p("fixture.rs:62:4 flow_arg_string_id");
    x
}

mod flow_arg_string_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_id(x: String) -> String;
    }
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:74:8 flow_arg_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_ffi::flow_arg_string_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_id")]
extern "C"
fn ctrl_1_id(x: i64) -> i64 {
    let _a = p("fixture.rs:85:4 ctrl_1_id");
    x
}

mod ctrl_1_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_id(x: i64) -> i64;
    }
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:97:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let r = unsafe { ctrl_1_ffi::ctrl_1_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_id")]
extern "C"
fn ctrl_2_id(x: String) -> String {
    let _a = p("fixture.rs:108:4 ctrl_2_id");
    x
}

mod ctrl_2_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_id(x: String) -> String;
    }
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:120:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let r = unsafe { ctrl_2_ffi::ctrl_2_id(a) };
    sink_string(r);
}
