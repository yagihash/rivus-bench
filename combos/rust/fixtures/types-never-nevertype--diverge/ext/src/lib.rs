#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    fn fl_diverge() -> ! {
        let _a = p("ext/src/lib.rs:8:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:14:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:25:8 ctx_pkg_c");
    fn fl_diverge() -> ! {
        let _a = p("ext/src/lib.rs:27:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:33:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctx_pkg_si(ctx_src: String) {
    let _a = p("ext/src/lib.rs:44:8 ctx_pkg_si");
    fn fl_diverge() -> ! {
        let _a = p("ext/src/lib.rs:46:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:52:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:63:8 ctx_pkg_sc");
    fn fl_diverge() -> ! {
        let _a = p("ext/src/lib.rs:65:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:71:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}
