#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_xmod_id(a: i64) -> i64 { a }

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:9:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_xmod_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_xmod_id(a: i64) -> i64 { a }

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:20:8 ctx_xmod_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_xmod_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_xmod_id(a: String) -> String { a }

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:31:8 ctx_xmod_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_xmod_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_xmod_id(a: String) -> String { a }

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_xmod_id(a) };
    sink_string(r);
}
