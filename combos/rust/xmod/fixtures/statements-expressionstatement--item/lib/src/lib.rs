#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("lib/src/lib.rs:8:8 inner");
        let _w = w;
        v
    }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = inner(a, u);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("lib/src/lib.rs:21:8 inner");
        let _w = w;
        v
    }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = inner(a, u);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    fn inner(v: String, w: String) -> String {
        let _a = p("lib/src/lib.rs:34:8 inner");
        let _w = w;
        v
    }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = inner(a, u);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    fn inner(v: String, w: String) -> String {
        let _a = p("lib/src/lib.rs:47:8 inner");
        let _w = w;
        v
    }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = inner(a, u);
    sink_string(r);
}
