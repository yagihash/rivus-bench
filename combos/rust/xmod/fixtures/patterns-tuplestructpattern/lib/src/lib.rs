#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct W<T>(T, T);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = 30;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:18:8 ctx_xmod_c");
    struct W<T>(T, T);
    let a: i64 = 10;
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = ctx_src;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_se");
    struct W<T>(T, T);
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let w = W(a, b);
    let _u: String = "c30".to_string();
    let W(p, q) = w;
    let z: String = p + &q;
    sink_string(z);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_sc");
    struct W<T>(T, T);
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let w = W(a, b);
    let _u: String = ctx_src;
    let W(p, q) = w;
    let z: String = p + &q;
    sink_string(z);
}
