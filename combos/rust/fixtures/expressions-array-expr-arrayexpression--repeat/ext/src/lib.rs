#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let _k = 20;
    let x: i64 = ctx_src;
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:15:8 ctx_pkg_c");
    let _k = ctx_src;
    let x: i64 = 10;
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:24:8 ctx_pkg_se");
    let _k = "c20".to_string();
    let x: String = ctx_src;
    let a = [&x; 3];
    let r = a[2].clone();
    sink_string(r);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:33:8 ctx_pkg_sc");
    let _k = ctx_src;
    let x: String = "c10".to_string();
    let a = [&x; 3];
    let r = a[2].clone();
    sink_string(r);
}
