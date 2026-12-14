#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("lib/src/lib.rs:10:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:16:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:25:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:33:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:39:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:43:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: 20 };
    let u: i64 = 30;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:61:8 ctx_xmod_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("lib/src/lib.rs:65:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:71:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:80:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:88:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:94:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:98:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: 10 };
    let y = FlY { v: 20 };
    let u: i64 = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:116:8 ctx_xmod_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("lib/src/lib.rs:120:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:126:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:135:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:143:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:149:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:153:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: ctx_src };
    let y = FlY { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:171:8 ctx_xmod_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("lib/src/lib.rs:175:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("lib/src/lib.rs:181:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlG<T> {
        fn fl_v(&self) -> T;
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:190:12 FlG::fl_m");
            self.fl_v()
        }
    }
    struct FlX<T> { v: T }
    struct FlY<T> { v: T }
    impl<T: Clone> FlG<T> for FlX<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:198:12 FlX::fl_v");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlG<T> for FlY<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:204:12 FlY::fl_v");
            self.v.clone()
        }
        fn fl_m(&self) -> T {
            let _a = p("lib/src/lib.rs:208:12 FlY::fl_m");
            let v = self.fl_v();
            v.fl_bump()
        }
    }
    let x = FlX { v: "c10".to_string() };
    let y = FlY { v: "c20".to_string() };
    let u: String = ctx_src;
    let r;
    if crate::rt::d() {
        r = x.fl_m();
    } else {
        r = y.fl_m();
    }
    sink_string(r);
}
