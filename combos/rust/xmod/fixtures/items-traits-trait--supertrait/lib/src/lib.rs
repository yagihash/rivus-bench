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
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("lib/src/lib.rs:22:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("lib/src/lib.rs:30:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_b();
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
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("lib/src/lib.rs:58:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("lib/src/lib.rs:66:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_b();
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
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("lib/src/lib.rs:94:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("lib/src/lib.rs:102:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_b();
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
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("lib/src/lib.rs:130:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("lib/src/lib.rs:138:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_b();
    sink_string(r);
}
