#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:15:8 ctx_xmod_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:24:8 ctx_xmod_se");
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:33:8 ctx_xmod_sc");
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}
