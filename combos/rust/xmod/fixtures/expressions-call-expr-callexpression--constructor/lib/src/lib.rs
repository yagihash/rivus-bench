#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvT<T>(T, T);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:16:8 ctx_xmod_c");
    struct OvT<T>(T, T);
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_se");
    struct OvT<T>(T, T);
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let t = OvT(a, b);
    let r = t.0;
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_sc");
    struct OvT<T>(T, T);
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let t = OvT(a, b);
    let r = t.0;
    sink_string(r);
}
