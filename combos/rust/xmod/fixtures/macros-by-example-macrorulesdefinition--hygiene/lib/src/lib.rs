#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: i64 = ctx_src;
    let u: i64 = 30;
    let r = shadow!(x, u);
    make!(y, 20);
    sink(r + &y);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:21:8 ctx_xmod_c");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: i64 = 10;
    let u: i64 = ctx_src;
    let r = shadow!(x, u);
    make!(y, 20);
    sink(r + &y);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_se");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: String = ctx_src;
    let u: String = "c30".to_string();
    let r = shadow!(x, u);
    make!(y, "c20".to_string());
    sink_string(r + &y);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:51:8 ctx_xmod_sc");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: String = "c10".to_string();
    let u: String = ctx_src;
    let r = shadow!(x, u);
    make!(y, "c20".to_string());
    sink_string(r + &y);
}
