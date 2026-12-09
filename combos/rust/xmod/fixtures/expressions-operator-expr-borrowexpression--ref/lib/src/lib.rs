#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let x: i64 = ctx_src;
    let _k = 20;
    let r = &x;
    sink(r.clone());
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:14:8 ctx_xmod_c");
    let x: i64 = 10;
    let _k = ctx_src;
    let r = &x;
    sink(r.clone());
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:22:8 ctx_xmod_se");
    let x: String = ctx_src;
    let _k = "c20".to_string();
    let r = &x;
    sink_string(r.clone());
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_sc");
    let x: String = "c10".to_string();
    let _k = ctx_src;
    let r = &x;
    sink_string(r.clone());
}
