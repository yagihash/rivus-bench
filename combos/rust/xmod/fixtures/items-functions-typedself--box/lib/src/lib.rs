#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:20:8 ctx_xmod_c");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = ctx_src;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:34:8 ctx_xmod_se");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:48:8 ctx_xmod_sc");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = ctx_src;
    let r = c.fl_open();
    sink_string(r);
}
