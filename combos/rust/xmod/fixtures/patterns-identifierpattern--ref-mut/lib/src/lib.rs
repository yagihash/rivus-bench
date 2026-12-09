#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let b: i64 = 20;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:27:8 ctx_xmod_c");
    let b: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:48:8 ctx_xmod_se");
    let b: String = "c20".to_string();
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:69:8 ctx_xmod_sc");
    let b: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = "c10".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}
