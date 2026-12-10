#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:8:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink(r);
        break;
    }
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:22:8 ctx_xmod_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:24:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink(r);
        break;
    }
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:38:8 ctx_xmod_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:40:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink_string(r);
        break;
    }
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:54:8 ctx_xmod_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:56:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink_string(r);
        break;
    }
}
