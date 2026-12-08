use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:8:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:32:8 ctx_file_c");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:37:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:61:8 ctx_file_si");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:66:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:90:8 ctx_file_sc");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:95:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink_string(if crate::rt::d() { first } else { second });
}
