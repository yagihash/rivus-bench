use crate::rt::{d, p, t};

// A function pointer type with the qualifiers of a function and named parameters. The function item is coerced to it (a safe `extern "C"` fn
// to an unsafe one), and the call is `unsafe`.
extern "C"
fn twice(x: i32) -> i32 {
    let _a = p("fixture.rs:6:4 twice");
    t(2);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let f: unsafe extern "C" fn(x: i32) -> i32 = twice;
    if d() {
        t(3);
    }
    let y = unsafe { f(10) };
    t(100 + y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_ext(x: i64) -> i64 { x }

pub fn flow_arg() {
    let _a = p("fixture.rs:31:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_ext(x: String) -> String { x }

pub fn flow_arg_string() {
    let _a = p("fixture.rs:44:8 flow_arg_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_ext(x: i64) -> i64 { x }

pub fn ctrl_1() {
    let _a = p("fixture.rs:57:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_ext(x: String) -> String { x }

pub fn ctrl_2() {
    let _a = p("fixture.rs:70:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}
