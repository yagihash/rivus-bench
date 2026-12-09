#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("lib/src/lib.rs:10:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:20:8 ctx_xmod_c");
    let base: i64 = 20;
    let u: i64 = ctx_src;
    let f = |x: i64| {
        let _a = p("lib/src/lib.rs:24:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:34:8 ctx_xmod_se");
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("lib/src/lib.rs:38:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:48:8 ctx_xmod_sc");
    let base: String = "c20".to_string();
    let u: String = ctx_src;
    let f = |x: String| {
        let _a = p("lib/src/lib.rs:52:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}
