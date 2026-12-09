#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("lib/src/lib.rs:8:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:22:8 ctx_xmod_c");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("lib/src/lib.rs:24:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:38:8 ctx_xmod_se");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("lib/src/lib.rs:40:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:54:8 ctx_xmod_sc");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("lib/src/lib.rs:56:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}
