#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:23:8 ctx_pkg_i");
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:40:8 ctx_pkg_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:57:8 ctx_pkg_se");
    let a: String = ctx_src;
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:74:8 ctx_pkg_sc");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}
