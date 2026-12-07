use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:8:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("carrier.rs:13:12 set");
            self.0 = v;
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    sink(m.0);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:26:8 ctx_file_c");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:31:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("carrier.rs:36:12 set");
            self.0 = v;
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let mut m = OvM(a);
    m.set(b);
    sink(m.0);
}
