#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:14:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:36:8 ctx_pkg_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:44:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:66:8 ctx_pkg_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:74:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:96:8 ctx_pkg_se");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:104:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctx_pkg_si(ctx_src: String) {
    let _a = p("ext/src/lib.rs:126:8 ctx_pkg_si");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:134:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:156:8 ctx_pkg_sc");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:164:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}
