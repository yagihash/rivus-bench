#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("lib/src/lib.rs:10:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("lib/src/lib.rs:16:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("lib/src/lib.rs:26:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:47:8 ctx_xmod_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("lib/src/lib.rs:51:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("lib/src/lib.rs:57:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("lib/src/lib.rs:67:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:88:8 ctx_xmod_se");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("lib/src/lib.rs:92:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("lib/src/lib.rs:98:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("lib/src/lib.rs:108:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:129:8 ctx_xmod_sc");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("lib/src/lib.rs:133:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("lib/src/lib.rs:139:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("lib/src/lib.rs:149:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}
