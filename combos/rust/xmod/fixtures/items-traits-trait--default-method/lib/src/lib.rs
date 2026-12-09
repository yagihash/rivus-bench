#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("lib/src/lib.rs:11:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("lib/src/lib.rs:19:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:27:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:38:8 ctx_xmod_c");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("lib/src/lib.rs:43:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("lib/src/lib.rs:51:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:59:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_twice();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:70:8 ctx_xmod_se");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("lib/src/lib.rs:75:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("lib/src/lib.rs:83:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:91:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_twice();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:102:8 ctx_xmod_sc");
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("lib/src/lib.rs:107:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlG<T: FlDbl> {
        fn fl_v(&self) -> T;
        fn fl_twice(&self) -> T {
            let _a = p("lib/src/lib.rs:115:12 FlG::fl_twice");
            let v = self.fl_v();
            v.fl_dbl()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
        fn fl_v(&self) -> T {
            let _a = p("lib/src/lib.rs:123:12 FlCell::fl_v");
            self.v.clone()
        }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_twice();
    sink_string(r);
}
