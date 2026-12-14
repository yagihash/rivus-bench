#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};

pub fn ctx_pkg_e(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("ext/src/lib.rs:10:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("ext/src/lib.rs:16:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("ext/src/lib.rs:27:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("ext/src/lib.rs:33:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    r
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:47:8 ctx_pkg_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("ext/src/lib.rs:51:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("ext/src/lib.rs:57:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("ext/src/lib.rs:68:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("ext/src/lib.rs:74:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    r
}
