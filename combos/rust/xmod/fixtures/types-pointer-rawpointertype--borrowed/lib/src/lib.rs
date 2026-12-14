#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:10:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:16:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:36:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:42:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:58:8 ctx_xmod_se");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:62:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:68:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:84:8 ctx_xmod_sc");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("lib/src/lib.rs:88:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("lib/src/lib.rs:94:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}
