#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};

pub fn ctx_pkg_e(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("ext/src/lib.rs:9:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:24:8 ctx_pkg_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("ext/src/lib.rs:27:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}
