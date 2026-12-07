#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("ext/src/lib.rs:9:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("ext/src/lib.rs:18:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:35:8 ctx_pkg_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("ext/src/lib.rs:38:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("ext/src/lib.rs:47:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}
