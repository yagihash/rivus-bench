#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let _k = 20;
    let b: i64 = ctx_src;
    let r = ..=b;
    sink(r.end);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:14:8 ctx_pkg_c");
    let _k = ctx_src;
    let b: i64 = 10;
    let r = ..=b;
    sink(r.end);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:22:8 ctx_pkg_se");
    let _k = "c20".to_string();
    let b: String = ctx_src;
    let r = ..=b;
    sink_string(r.end);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:30:8 ctx_pkg_sc");
    let _k = ctx_src;
    let b: String = "c10".to_string();
    let r = ..=b;
    sink_string(r.end);
}
