#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("lib/src/lib.rs:11:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:20:8 ctx_xmod_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("lib/src/lib.rs:25:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:34:8 ctx_xmod_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let s = Box::new(a);
    let eat = || {
        let _a = p("lib/src/lib.rs:39:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:48:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("lib/src/lib.rs:53:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink_string(r);
}
