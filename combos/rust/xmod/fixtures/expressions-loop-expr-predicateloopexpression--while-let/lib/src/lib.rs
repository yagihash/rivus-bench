#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:23:8 ctx_xmod_c");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:40:8 ctx_xmod_se");
    let a: String = ctx_src;
    let mut o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:57:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}
