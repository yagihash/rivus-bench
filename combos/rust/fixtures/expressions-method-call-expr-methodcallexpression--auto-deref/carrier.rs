use crate::rt::{p, d, sink, sink_string};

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
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink(q);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:28:8 ctx_file_c");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:33:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("carrier.rs:38:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink(q);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:53:8 ctx_file_se");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:58:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("carrier.rs:63:12 set");
            self.0 = v;
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink_string(q);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:78:8 ctx_file_sc");
    struct OvM<T>(T);
    
    impl<T: Clone> OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("carrier.rs:83:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    
        fn set(&mut self, v: T) {
            let _a = p("carrier.rs:88:12 set");
            self.0 = v;
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = &m;
    let rr = &r;
    let q = rr.add(b);
    sink_string(q);
}
