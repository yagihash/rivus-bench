#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

fn flow_ok_arm_pkg_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("ext/src/lib.rs:6:4 flow_ok_arm_pkg_open");
    x
}

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:14:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_pkg_open(v);
    sink(r);
}

fn ctrl_1_pkg_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("ext/src/lib.rs:29:4 ctrl_1_pkg_open");
    x
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:37:8 ctx_pkg_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_pkg_open(v);
    sink(r);
}
