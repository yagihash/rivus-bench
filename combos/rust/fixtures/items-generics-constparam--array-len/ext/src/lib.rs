#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

fn flow_elem_pkg_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("ext/src/lib.rs:6:4 flow_elem_pkg_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:12:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_pkg_first(arr);
    sink(r);
}

fn ctrl_1_pkg_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("ext/src/lib.rs:21:4 ctrl_1_pkg_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:27:8 ctx_pkg_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_pkg_first(arr);
    sink(r);
}
