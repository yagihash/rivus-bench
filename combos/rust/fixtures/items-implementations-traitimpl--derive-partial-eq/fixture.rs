use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:20:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:30:12 eq");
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

pub fn flow_left_call() {
    let _a = p("fixture.rs:51:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:57:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:63:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:69:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:79:12 eq");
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

pub fn flow_left_file() {
    let _a = p("fixture.rs:100:8 flow_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:106:8 flow_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:112:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:115:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:120:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:130:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:160:8 CtxImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:165:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:175:16 eq");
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
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:197:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:208:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:217:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:227:12 eq");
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

pub fn flow_left_elem() {
    let _a = p("fixture.rs:248:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:256:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:266:12 eq");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:287:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:292:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:301:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:311:12 eq");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:332:8 ctx_call_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:337:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:347:12 eq");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:368:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:374:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:380:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:386:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:396:12 eq");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:417:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:423:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:429:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:432:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:437:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:447:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:477:8 CtxImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:482:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:492:16 eq");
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
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:514:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:525:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:534:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:544:12 eq");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:565:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:573:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:583:12 eq");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:604:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:609:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:618:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:628:12 eq");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:649:8 ctx_call_se");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:654:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:664:12 eq");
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

pub fn flow_left_string_call() {
    let _a = p("fixture.rs:685:8 flow_left_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_left_string_generic() {
    let _a = p("fixture.rs:691:8 flow_left_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:697:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:703:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:713:12 eq");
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

pub fn flow_left_string_file() {
    let _a = p("fixture.rs:734:8 flow_left_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_left_string_pkg() {
    let _a = p("fixture.rs:740:8 flow_left_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_left_string_closure() {
    let _a = p("fixture.rs:746:8 flow_left_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:749:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:754:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:764:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:794:8 CtxImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:799:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:809:16 eq");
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
}

pub fn flow_left_string_iface() {
    let _a = p("fixture.rs:831:8 flow_left_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_left_string_field() {
    let _a = p("fixture.rs:842:8 flow_left_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:851:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:861:12 eq");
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

pub fn flow_left_string_elem() {
    let _a = p("fixture.rs:882:8 flow_left_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:890:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:900:12 eq");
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

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:921:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_left_string_ref() {
    let _a = p("fixture.rs:926:8 flow_left_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:935:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:945:12 eq");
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

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:966:8 ctx_call_sc");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:971:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:981:12 eq");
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

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1002:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1008:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1014:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1020:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1030:12 eq");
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

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1051:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1057:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1063:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1066:18 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1071:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1081:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1111:8 CtxImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1116:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1126:16 eq");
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
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1148:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1159:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1168:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1178:12 eq");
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

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1199:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1207:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1217:12 eq");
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

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1238:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1243:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:1252:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:1262:12 eq");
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

pub fn flow_left_bound() {
    let _a = p("fixture.rs:1283:8 flow_left_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1289:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1301:8 CtxBoundImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1306:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1316:16 eq");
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
}

pub fn flow_left_impl_arg() {
    let _a = p("fixture.rs:1338:8 flow_left_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1344:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1356:8 CtxImplArgImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1361:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1371:16 eq");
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
}

pub fn flow_left_impl_ret() {
    let _a = p("fixture.rs:1393:8 flow_left_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1400:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1412:8 CtxMakeImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1417:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1427:16 eq");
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
}

pub fn flow_left_bound_dyn() {
    let _a = p("fixture.rs:1449:8 flow_left_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1455:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1467:8 CtxDynImplE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1472:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1482:16 eq");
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
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1504:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1510:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1522:8 CtxBoundImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1527:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1537:16 eq");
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
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1559:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1565:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1577:8 CtxImplArgImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1582:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1592:16 eq");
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
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1614:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1621:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1633:8 CtxMakeImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1638:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1648:16 eq");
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
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1670:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1676:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1688:8 CtxDynImplC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1693:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1703:16 eq");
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
}

pub fn flow_left_string_bound() {
    let _a = p("fixture.rs:1725:8 flow_left_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1731:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1743:8 CtxBoundImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1748:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1758:16 eq");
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
}

pub fn flow_left_string_impl_arg() {
    let _a = p("fixture.rs:1780:8 flow_left_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1786:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1798:8 CtxImplArgImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1803:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1813:16 eq");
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
}

pub fn flow_left_string_impl_ret() {
    let _a = p("fixture.rs:1835:8 flow_left_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1842:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1854:8 CtxMakeImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1859:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1869:16 eq");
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
}

pub fn flow_left_string_bound_dyn() {
    let _a = p("fixture.rs:1891:8 flow_left_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1897:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1909:8 CtxDynImplSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1914:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1924:16 eq");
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
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1946:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1952:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1964:8 CtxBoundImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:1969:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:1979:16 eq");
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
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2001:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2007:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2019:8 CtxImplArgImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2024:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2034:16 eq");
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
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2056:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2063:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2075:8 CtxMakeImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2080:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2090:16 eq");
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
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2112:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2118:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2130:8 CtxDynImplSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:2135:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:2145:16 eq");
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
}
