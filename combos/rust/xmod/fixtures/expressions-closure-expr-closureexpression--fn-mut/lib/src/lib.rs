#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("lib/src/lib.rs:10:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:21:8 ctx_xmod_c");
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("lib/src/lib.rs:25:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_se");
    let mut total: String = "c20".to_string();
    let u: String = "c30".to_string();
    let mut bump = |by: String| {
        let _a = p("lib/src/lib.rs:40:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = ctx_src;
    bump(a);
    sink_string(total);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:51:8 ctx_xmod_sc");
    let mut total: String = "c20".to_string();
    let u: String = ctx_src;
    let mut bump = |by: String| {
        let _a = p("lib/src/lib.rs:55:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = "c10".to_string();
    bump(a);
    sink_string(total);
}
