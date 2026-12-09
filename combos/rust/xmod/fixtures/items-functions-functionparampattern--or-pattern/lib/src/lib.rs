#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

fn flow_ok_arm_xmod_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("lib/src/lib.rs:6:4 flow_ok_arm_xmod_open");
    x
}

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:14:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_xmod_open(v);
    sink(r);
}

fn ctrl_1_xmod_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("lib/src/lib.rs:29:4 ctrl_1_xmod_open");
    x
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:37:8 ctx_xmod_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_xmod_open(v);
    sink(r);
}

fn flow_ok_arm_string_xmod_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("lib/src/lib.rs:52:4 flow_ok_arm_string_xmod_open");
    x
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:60:8 ctx_xmod_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_xmod_open(v);
    sink_string(r);
}

fn ctrl_2_xmod_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("lib/src/lib.rs:75:4 ctrl_2_xmod_open");
    x
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:83:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_xmod_open(v);
    sink_string(r);
}
