#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:11:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:22:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:28:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:47:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:58:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:64:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:78:8 ctx_xmod_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:83:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:94:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:100:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:114:8 ctx_xmod_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:119:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:130:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("lib/src/lib.rs:136:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = fl_make(a);
    let r = o.fl_n();
    sink_string(r);
}
