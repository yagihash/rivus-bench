#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("lib/src/lib.rs:12:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("lib/src/lib.rs:19:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:35:8 ctx_xmod_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("lib/src/lib.rs:41:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("lib/src/lib.rs:48:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:64:8 ctx_xmod_se");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("lib/src/lib.rs:70:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("lib/src/lib.rs:77:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:93:8 ctx_xmod_sc");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("lib/src/lib.rs:99:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("lib/src/lib.rs:106:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = "c20".to_string();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = "c30".to_string();
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}
