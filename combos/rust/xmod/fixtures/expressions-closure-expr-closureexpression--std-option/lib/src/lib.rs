#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("lib/src/lib.rs:15:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("lib/src/lib.rs:19:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("lib/src/lib.rs:35:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("lib/src/lib.rs:39:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:46:8 ctx_xmod_se");
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("lib/src/lib.rs:55:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("lib/src/lib.rs:59:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:66:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("lib/src/lib.rs:75:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("lib/src/lib.rs:79:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}
