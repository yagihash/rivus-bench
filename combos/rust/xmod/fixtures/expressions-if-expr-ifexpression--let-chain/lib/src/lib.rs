#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:28:8 ctx_xmod_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:50:8 ctx_xmod_se");
    let a1: String = ctx_src;
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:72:8 ctx_xmod_sc");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = ctx_src;
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}
