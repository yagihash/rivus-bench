#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let _u: i64 = 30;
    let [p, q] = arr;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:17:8 ctx_pkg_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let _u: i64 = ctx_src;
    let [p, q] = arr;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:28:8 ctx_pkg_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let _u: String = "c30".to_string();
    let [p, q] = arr;
    let z: String = p + &q;
    sink_string(z);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:39:8 ctx_pkg_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let _u: String = ctx_src;
    let [p, q] = arr;
    let z: String = p + &q;
    sink_string(z);
}
