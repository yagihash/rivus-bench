#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:16:8 ctx_xmod_c");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let b = a.clone();
    sink(b.v);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_se");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let b = a.clone();
    sink_string(b.v);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_sc");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let b = a.clone();
    sink_string(b.v);
}
