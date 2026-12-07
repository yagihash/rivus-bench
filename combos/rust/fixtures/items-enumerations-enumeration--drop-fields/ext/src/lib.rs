#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:10:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = 30;
    let x = FlD { v: ctx_src };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:30:8 ctx_pkg_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:34:12 drop");
            sink(self.v.clone());
        }
    }
    enum FlE {
        One(FlD),
        Two(FlD, FlD),
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let e = if crate::rt::d() {
        std::mem::forget(y);
        FlE::One(x)
    } else {
        FlE::Two(x, y)
    };
}
