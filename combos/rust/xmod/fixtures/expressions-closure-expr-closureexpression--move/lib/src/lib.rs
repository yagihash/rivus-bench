#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("lib/src/lib.rs:9:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("lib/src/lib.rs:22:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    let mut x: String = ctx_src;
    let f = move || {
        let _a = p("lib/src/lib.rs:35:18 closure");
        x
    };
    x = "c20".to_string();
    let w = x;
    let r = f();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    let mut x: String = "c10".to_string();
    let f = move || {
        let _a = p("lib/src/lib.rs:48:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink_string(r);
}
