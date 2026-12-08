use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:12:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:25:8 ctx_file_c");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:34:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:47:8 ctx_file_se");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:56:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:69:8 ctx_file_sc");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:78:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}
