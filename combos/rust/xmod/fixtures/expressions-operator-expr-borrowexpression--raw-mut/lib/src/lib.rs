#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let mut x: i64 = ctx_src;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    sink(if crate::rt::d() { seen } else { x });
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:16:8 ctx_xmod_c");
    let mut x: i64 = 10;
    let _k = ctx_src;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    sink(if crate::rt::d() { seen } else { x });
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_se");
    let mut x: String = ctx_src;
    let _k = "c30".to_string();
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = "c20".to_string(); }
    sink_string(if crate::rt::d() { seen } else { x });
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_sc");
    let mut x: String = "c10".to_string();
    let _k = ctx_src;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = "c20".to_string(); }
    sink_string(if crate::rt::d() { seen } else { x });
}
