#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    trait FlStep {
        fn fl_up(self) -> Self;
        fn fl_down(self) -> Self;
    }
    impl FlStep for i64 {
        fn fl_up(self) -> i64 { self + 1 }
        fn fl_down(self) -> i64 { self - 1 }
    }
    impl FlStep for String {
        fn fl_up(mut self) -> String {
            let _a = p("ext/src/lib.rs:17:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("ext/src/lib.rs:22:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("ext/src/lib.rs:29:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("ext/src/lib.rs:33:8 fl_dec");
        x.fl_down()
    }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:48:8 ctx_pkg_c");
    trait FlStep {
        fn fl_up(self) -> Self;
        fn fl_down(self) -> Self;
    }
    impl FlStep for i64 {
        fn fl_up(self) -> i64 { self + 1 }
        fn fl_down(self) -> i64 { self - 1 }
    }
    impl FlStep for String {
        fn fl_up(mut self) -> String {
            let _a = p("ext/src/lib.rs:59:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("ext/src/lib.rs:64:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("ext/src/lib.rs:71:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("ext/src/lib.rs:75:8 fl_dec");
        x.fl_down()
    }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}
