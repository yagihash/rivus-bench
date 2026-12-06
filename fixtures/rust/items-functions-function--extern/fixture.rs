use crate::rt::{d, p, t};

// An `extern "C" fn` defined in Rust and called from Rust: an ordinary call with another calling convention. The ABI string is on a line of its
// own: the probe's column is read from the line of the name, which a string in front of it would shift.
extern "C"
fn twice(x: i32) -> i32 {
    let _a = p("fixture.rs:6:4 twice");
    t(2);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = twice(x);
    t(100 + y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_id(a: i64) -> i64 { a }

pub fn flow_arg() {
    let _a = p("fixture.rs:31:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let r = flow_arg_id(a);
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_id(a: String) -> String { a }

pub fn flow_arg_string() {
    let _a = p("fixture.rs:42:8 flow_arg_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let r = flow_arg_string_id(a);
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_id(a: i64) -> i64 { a }

pub fn ctrl_1() {
    let _a = p("fixture.rs:53:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let r = ctrl_1_id(a);
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_id(a: String) -> String { a }

pub fn ctrl_2() {
    let _a = p("fixture.rs:64:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let r = ctrl_2_id(a);
    sink_string(r);
}
