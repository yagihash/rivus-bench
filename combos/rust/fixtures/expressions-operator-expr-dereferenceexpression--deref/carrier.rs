use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("carrier.rs:9:12 deref");
            &self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:21:8 ctx_file_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("carrier.rs:27:12 deref");
            &self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_se");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("carrier.rs:45:12 deref");
            &self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c20".to_string();
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:57:8 ctx_file_sc");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("carrier.rs:63:12 deref");
            &self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
}
