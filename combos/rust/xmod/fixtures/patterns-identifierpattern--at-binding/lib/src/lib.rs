#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let c: i64 = ctx_src;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:18:8 ctx_xmod_c");
    let c: i64 = 20;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_se");
    let c: String = ctx_src;
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_sc");
    let c: String = "c20".to_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}
