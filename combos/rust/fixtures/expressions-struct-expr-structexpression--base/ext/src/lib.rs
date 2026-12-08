#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:20:8 ctx_pkg_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:34:8 ctx_pkg_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:48:8 ctx_pkg_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}
