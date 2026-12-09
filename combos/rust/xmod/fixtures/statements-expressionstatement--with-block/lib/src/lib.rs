#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:16:8 ctx_xmod_c");
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_se");
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_sc");
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}
