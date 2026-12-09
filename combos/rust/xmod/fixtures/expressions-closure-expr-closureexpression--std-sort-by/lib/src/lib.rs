#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("lib/src/lib.rs:12:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:22:8 ctx_xmod_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("lib/src/lib.rs:28:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:38:8 ctx_xmod_se");
    let i1: String = ctx_src;
    let i2: String = "c20".to_string();
    let mut v: [String; 2] = [i1, i2];
    let u: String = "c30".to_string();
    v.sort_by(|a, b| {
        let _a = p("lib/src/lib.rs:44:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:54:8 ctx_xmod_sc");
    let i1: String = "c10".to_string();
    let i2: String = "c20".to_string();
    let mut v: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("lib/src/lib.rs:60:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}
