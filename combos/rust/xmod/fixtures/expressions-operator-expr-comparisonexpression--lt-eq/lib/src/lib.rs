#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("lib/src/lib.rs:13:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("lib/src/lib.rs:20:12 key");
            let n = self.len() - 2;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("lib/src/lib.rs:30:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("lib/src/lib.rs:37:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a <= b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x <= y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:58:8 ctx_xmod_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("lib/src/lib.rs:65:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("lib/src/lib.rs:72:12 key");
            let n = self.len() - 2;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("lib/src/lib.rs:82:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("lib/src/lib.rs:89:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a <= b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x <= y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:110:8 ctx_xmod_se");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("lib/src/lib.rs:117:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("lib/src/lib.rs:124:12 key");
            let n = self.len() - 2;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("lib/src/lib.rs:134:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("lib/src/lib.rs:141:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = ctx_src;
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = "c20".to_string();
    let r = (a <= b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x <= y) as i64;
    sink(r * 2 + s);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:162:8 ctx_xmod_sc");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("lib/src/lib.rs:169:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("lib/src/lib.rs:176:12 key");
            let n = self.len() - 2;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("lib/src/lib.rs:186:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("lib/src/lib.rs:193:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: String = "c10".to_string();
    let b0: String = "c30".to_string();
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a <= b) as i64;
    let e0: String = "c50".to_string();
    let g0: String = "c70".to_string();
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x <= y) as i64;
    sink(r * 2 + s);
}
