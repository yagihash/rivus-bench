#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: i64 = 30;
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:23:8 ctx_xmod_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: i64 = ctx_src;
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:40:8 ctx_xmod_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: String = "c30".to_string();
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:57:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: String = ctx_src;
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink_string(x);
}
