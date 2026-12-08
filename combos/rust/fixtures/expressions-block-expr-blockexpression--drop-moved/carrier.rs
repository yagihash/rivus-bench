use crate::rt::{p, sink, sink_string};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:7:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:13:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:24:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("carrier.rs:32:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:47:8 ctx_file_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:51:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:57:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:68:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("carrier.rs:76:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_file_si(ctx_src: String) {
    let _a = p("carrier.rs:91:8 ctx_file_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:95:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:101:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:112:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("carrier.rs:120:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:135:8 ctx_file_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:139:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:145:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("carrier.rs:156:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("carrier.rs:164:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}
