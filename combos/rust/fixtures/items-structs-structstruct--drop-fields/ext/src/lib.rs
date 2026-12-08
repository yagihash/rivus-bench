#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:10:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:26:8 ctx_pkg_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:30:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_pkg_si(ctx_src: String) {
    let _a = p("ext/src/lib.rs:46:8 ctx_pkg_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:50:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:66:8 ctx_pkg_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:70:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}
