#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:21:8 ctx_xmod_c");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_se");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: String = match c {
        0..=2 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:51:8 ctx_xmod_sc");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: String = match c {
        0..=2 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}
