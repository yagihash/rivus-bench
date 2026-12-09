#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_take(self) -> T { self.v }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_take();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_take(self) -> T { self.v }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_take();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_take(self) -> T { self.v }
    }
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_take();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_take(self) -> T { self.v }
    }
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_take();
    sink_string(r);
}
