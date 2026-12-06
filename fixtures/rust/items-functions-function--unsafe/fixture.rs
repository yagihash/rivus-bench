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

use crate::rt::{sink, sink_string, source, source_string};

unsafe fn flow_arg_id(a: i64) -> i64 { a }

pub fn flow_arg() {
    let _a = p("fixture.rs:28:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let r = unsafe { flow_arg_id(a) };
    sink(r);
}

unsafe fn flow_arg_string_id(a: String) -> String { a }

pub fn flow_arg_string() {
    let _a = p("fixture.rs:38:8 flow_arg_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_id(a) };
    sink_string(r);
}

unsafe fn ctrl_1_id(a: i64) -> i64 { a }

pub fn ctrl_1() {
    let _a = p("fixture.rs:48:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let r = unsafe { ctrl_1_id(a) };
    sink(r);
}

unsafe fn ctrl_2_id(a: String) -> String { a }

pub fn ctrl_2() {
    let _a = p("fixture.rs:58:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let r = unsafe { ctrl_2_id(a) };
    sink_string(r);
}
