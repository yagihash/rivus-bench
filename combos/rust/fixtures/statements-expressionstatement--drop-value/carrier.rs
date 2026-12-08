use crate::rt::{p, sink, sink_string};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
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
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:32:8 ctx_file_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:40:12 drop");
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
    sink(first);
    let _ = &g;
}

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:61:8 ctx_file_si");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:69:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:90:8 ctx_file_sc");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:98:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}
