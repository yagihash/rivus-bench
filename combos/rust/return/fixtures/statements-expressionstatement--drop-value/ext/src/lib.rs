#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};

pub fn ctx_pkg_i(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:15:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    ctx_res = first;
    let _ = &g;
    ctx_res
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:37:8 ctx_pkg_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:46:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    ctx_res = first;
    let _ = &g;
    ctx_res
}
