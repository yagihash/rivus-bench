#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

fn flow_part_first_pkg_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:8:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_pkg_cat((a, b));
    sink(r);
}

fn ctrl_1_pkg_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:19:8 ctx_pkg_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_pkg_cat((a, b));
    sink(r);
}
