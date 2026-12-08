use crate::rt::{p, d, sink, sink_string};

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
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("carrier.rs:16:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:29:8 ctx_file_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("carrier.rs:35:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("carrier.rs:42:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    sink(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:55:8 ctx_file_se");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("carrier.rs:61:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("carrier.rs:68:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c30".to_string();
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:81:8 ctx_file_sc");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("carrier.rs:87:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("carrier.rs:94:12 deref_mut");
            &mut self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = "c20".to_string();
    sink_string(if crate::rt::d() { seen } else { w.0 });
}
