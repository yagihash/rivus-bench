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
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("carrier.rs:22:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    sink(r);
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
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("carrier.rs:54:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    sink(r);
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
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("carrier.rs:86:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: String = ctx_src;
    let c = FlCell::fl_new(a);
    let u: String = "c20".to_string();
    let r = c.fl_sum();
    sink_string(r);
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
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("carrier.rs:118:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: String = "c10".to_string();
    let c = FlCell::fl_new(a);
    let u: String = ctx_src;
    let r = c.fl_sum();
    sink_string(r);
}
