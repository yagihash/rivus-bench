#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:29:8 ctx_xmod_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:52:8 ctx_xmod_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    let x: String = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => "c30".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:75:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    let x: String = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => "c30".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}
