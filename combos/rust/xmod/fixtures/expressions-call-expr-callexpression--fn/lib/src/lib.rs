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
    let r = ov_first(a, b);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:18:8 ctx_xmod_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:20:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let r = ov_first(a, b);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:32:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:44:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn ctx_xmod_deep_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:54:8 ctx_xmod_deep_e");
    ctx_xmod_inner_e(ctx_src);
}

fn ctx_xmod_inner_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:59:4 ctx_xmod_inner_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:61:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = ov_first(a, b);
    sink(r);
}

pub struct ClientE;

impl ClientE {
    pub fn open(ctx_src: i64) {
        let _a = p("lib/src/lib.rs:74:12 ClientE::open");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("lib/src/lib.rs:76:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let r = ov_first(a, b);
        sink(r);
    }
}

pub fn ctx_xmod_deep_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:87:8 ctx_xmod_deep_c");
    ctx_xmod_inner_c(ctx_src);
}

fn ctx_xmod_inner_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:92:4 ctx_xmod_inner_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:94:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let r = ov_first(a, b);
    sink(r);
}

pub struct ClientC;

impl ClientC {
    pub fn open(ctx_src: i64) {
        let _a = p("lib/src/lib.rs:107:12 ClientC::open");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("lib/src/lib.rs:109:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let r = ov_first(a, b);
        sink(r);
    }
}

pub fn ctx_xmod_deep_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:120:8 ctx_xmod_deep_se");
    ctx_xmod_inner_se(ctx_src);
}

fn ctx_xmod_inner_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:125:4 ctx_xmod_inner_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:127:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = ov_first(a, b);
    sink_string(r);
}

pub struct ClientSE;

impl ClientSE {
    pub fn open(ctx_src: String) {
        let _a = p("lib/src/lib.rs:140:12 ClientSE::open");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("lib/src/lib.rs:142:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let r = ov_first(a, b);
        sink_string(r);
    }
}

pub fn ctx_xmod_deep_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:153:8 ctx_xmod_deep_sc");
    ctx_xmod_inner_sc(ctx_src);
}

fn ctx_xmod_inner_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:158:4 ctx_xmod_inner_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("lib/src/lib.rs:160:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let r = ov_first(a, b);
    sink_string(r);
}

pub struct ClientSC;

impl ClientSC {
    pub fn open(ctx_src: String) {
        let _a = p("lib/src/lib.rs:173:12 ClientSC::open");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("lib/src/lib.rs:175:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let r = ov_first(a, b);
        sink_string(r);
    }
}
