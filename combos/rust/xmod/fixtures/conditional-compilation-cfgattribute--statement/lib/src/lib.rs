#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:15:8 ctx_xmod_c");
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:24:8 ctx_xmod_se");
    #[cfg(any())]
    let v: String = "c10".to_string();
    #[cfg(all())]
    let v: String = ctx_src;
    sink_string(v);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:33:8 ctx_xmod_sc");
    #[cfg(any())]
    let v: String = ctx_src;
    #[cfg(all())]
    let v: String = "c20".to_string();
    sink_string(v);
}
