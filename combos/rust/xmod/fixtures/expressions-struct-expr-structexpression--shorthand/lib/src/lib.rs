#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = 30;
    let f: i64 = ctx_src;
    let g: i64 = 20;
    let s = OvS { f, g };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = ctx_src;
    let f: i64 = 10;
    let g: i64 = 20;
    let s = OvS { f, g };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = "c30".to_string();
    let f: String = ctx_src;
    let g: String = "c20".to_string();
    let s = OvS { f, g };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = ctx_src;
    let f: String = "c10".to_string();
    let g: String = "c20".to_string();
    let s = OvS { f, g };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}
