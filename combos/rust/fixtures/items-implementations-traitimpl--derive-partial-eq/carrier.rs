use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("carrier.rs:7:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("carrier.rs:13:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("carrier.rs:23:12 eq");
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

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:44:8 ctx_file_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("carrier.rs:48:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("carrier.rs:54:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("carrier.rs:64:12 eq");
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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:85:8 ctx_file_se");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("carrier.rs:89:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("carrier.rs:95:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("carrier.rs:105:12 eq");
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

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:126:8 ctx_file_sc");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("carrier.rs:130:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("carrier.rs:136:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("carrier.rs:146:12 eq");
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
