#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:22:8 ctx_xmod_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:38:8 ctx_xmod_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:54:8 ctx_xmod_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}
