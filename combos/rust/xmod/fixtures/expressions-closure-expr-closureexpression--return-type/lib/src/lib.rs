#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let u: i64 = 20;
    let f = |x: i64| -> i64 {
        let _a = p("lib/src/lib.rs:9:13 closure");
        x
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:18:8 ctx_xmod_c");
    let u: i64 = ctx_src;
    let f = |x: i64| -> i64 {
        let _a = p("lib/src/lib.rs:21:13 closure");
        x
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_se");
    let u: String = "c20".to_string();
    let f = |x: String| -> String {
        let _a = p("lib/src/lib.rs:33:13 closure");
        x
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_sc");
    let u: String = ctx_src;
    let f = |x: String| -> String {
        let _a = p("lib/src/lib.rs:45:13 closure");
        x
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}
