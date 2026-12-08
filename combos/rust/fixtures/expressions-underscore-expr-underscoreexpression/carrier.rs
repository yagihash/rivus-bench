use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:11:12 drop");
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

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:33:8 ctx_file_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:41:12 drop");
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

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:63:8 ctx_file_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:71:12 drop");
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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:93:8 ctx_file_se");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:101:12 drop");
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

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:123:8 ctx_file_si");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:131:12 drop");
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

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:153:8 ctx_file_sc");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:161:12 drop");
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
