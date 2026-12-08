use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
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
    
    struct FlCell<T> { v: T }
    
    impl<T: Acc> FlCell<T> {
        fn fl_add(&mut self, n: T) {
            let _a = p("carrier.rs:22:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: ctx_src };
    let n: i64 = 20;
    let u: i64 = 30;
    c.fl_add(n);
    sink(c.v.clone());
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:35:8 ctx_file_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:39:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:45:12 acc");
            format!("{}{}", self, v)
        }
    }
    
    struct FlCell<T> { v: T }
    
    impl<T: Acc> FlCell<T> {
        fn fl_add(&mut self, n: T) {
            let _a = p("carrier.rs:54:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: 10 };
    let n: i64 = 20;
    let u: i64 = ctx_src;
    c.fl_add(n);
    sink(c.v.clone());
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:67:8 ctx_file_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:71:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:77:12 acc");
            format!("{}{}", self, v)
        }
    }
    
    struct FlCell<T> { v: T }
    
    impl<T: Acc> FlCell<T> {
        fn fl_add(&mut self, n: T) {
            let _a = p("carrier.rs:86:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: ctx_src };
    let n: String = "c20".to_string();
    let u: String = "c30".to_string();
    c.fl_add(n);
    sink_string(c.v.clone());
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:99:8 ctx_file_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("carrier.rs:103:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("carrier.rs:109:12 acc");
            format!("{}{}", self, v)
        }
    }
    
    struct FlCell<T> { v: T }
    
    impl<T: Acc> FlCell<T> {
        fn fl_add(&mut self, n: T) {
            let _a = p("carrier.rs:118:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: "c10".to_string() };
    let n: String = "c20".to_string();
    let u: String = ctx_src;
    c.fl_add(n);
    sink_string(c.v.clone());
}
