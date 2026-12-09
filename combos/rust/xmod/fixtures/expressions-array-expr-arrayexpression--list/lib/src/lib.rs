#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:18:8 ctx_xmod_c");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_se");
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_sc");
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}
