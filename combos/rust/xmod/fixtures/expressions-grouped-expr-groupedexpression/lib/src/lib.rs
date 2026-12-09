#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:16:8 ctx_xmod_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink_string(r);
}
