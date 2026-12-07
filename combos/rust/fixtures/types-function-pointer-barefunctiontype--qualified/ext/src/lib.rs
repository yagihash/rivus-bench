#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_pkg_ext(x: i64) -> i64 { x }

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:9:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_pkg_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_pkg_ext(x: i64) -> i64 { x }

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:22:8 ctx_pkg_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_pkg_ext;
    let r = unsafe { f(a) };
    sink(r);
}
