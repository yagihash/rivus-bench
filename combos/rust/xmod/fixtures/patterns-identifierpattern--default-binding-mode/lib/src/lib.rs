#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:35:8 ctx_xmod_c");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:64:8 ctx_xmod_se");
    let a: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:93:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = ctx_src;
    let z: String = r + &x;
    sink_string(z);
}
