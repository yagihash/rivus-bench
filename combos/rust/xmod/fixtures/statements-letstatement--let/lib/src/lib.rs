#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let x: i64 = ctx_src;
    let y = x;
    let x: i64 = 20;
    let _u: i64 = 30;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:20:8 ctx_xmod_c");
    let x: i64 = 10;
    let y = x;
    let x: i64 = 20;
    let _u: i64 = ctx_src;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:34:8 ctx_xmod_se");
    let x: String = ctx_src;
    let y = x;
    let x: String = "c20".to_string();
    let _u: String = "c30".to_string();
    let z = if d() {
        y
    } else {
        x
    };
    sink_string(z);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:48:8 ctx_xmod_sc");
    let x: String = "c10".to_string();
    let y = x;
    let x: String = "c20".to_string();
    let _u: String = ctx_src;
    let z = if d() {
        y
    } else {
        x
    };
    sink_string(z);
}
