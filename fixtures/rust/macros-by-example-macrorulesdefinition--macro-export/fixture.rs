use crate::rt::{d, p, t};

// The macros of these fixtures say `#[collapse_debuginfo(yes)]`: the debug info of what they expand to is the invocation, so the call that the
// transcriber writes is found by the backtrace at the invocation site (`name!(`), where no call is written: the kind `macro-expansion`.
// Without the attribute the site is the call's own tokens in the transcriber (`CollapseDebuginfoAttribute#no`). Calls in the arguments of an
// invocation keep their own position, and are explicit calls.
fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:7:4 step");
    t(n);
    n
}

// `#[macro_export]` puts the macro at the root of the crate, whatever module it is defined in, and a path can name it: `crate::exported!()` is the
// same macro as `exported!()`.
#[macro_export]
#[collapse_debuginfo(yes)]
macro_rules! exported {
    () => {
        step(2)
    };
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let a = crate::exported!();
    if d() {
        t(a + exported!());
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[macro_export]
macro_rules! flow_macro_export_arg_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg() {
    let _a = p("fixture.rs:42:8 flow_macro_export_arg");
    let x: i64 = source();
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_exp!(y);
    let r = crate::flow_macro_export_arg_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string() {
    let _a = p("fixture.rs:56:8 flow_macro_export_arg_string");
    let x: String = source_string();
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_exp!(y);
    let r = crate::flow_macro_export_arg_string_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! ctrl_1_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:70:8 ctrl_1");
    let x: i64 = 10;
    let y: i64 = source();
    let other = crate::ctrl_1_exp!(y);
    let r = crate::ctrl_1_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! ctrl_2_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:84:8 ctrl_2");
    let x: String = "c10".to_string();
    let y: String = source_string();
    let other = crate::ctrl_2_exp!(y);
    let r = crate::ctrl_2_exp!(x);
    sink_string(r);
}
